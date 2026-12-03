/* Chrome loads this as a classic worker; Firefox loads shared.js first. */
if (!globalThis.Trn) importScripts('shared.js');

(() => {
  const { api, languages, maxChars, defaults, settings, normalizeServerUrl } = Trn;
  const connectionHelp = 'Could not reach the local trn server. Run trn start and check the server address in settings (default http://127.0.0.1:47831).';
  const failure = (error) => ({ ok: false, error });
  const startedTabs = new Map();

  async function requestJson(base, path, options, timeoutMs) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), timeoutMs);
    try {
      const response = await fetch(`${base}${path}`, {
        ...options, signal: controller.signal, credentials: 'omit',
      });
      let body;
      try { body = await response.json(); } catch {
        return failure(`The local trn server returned HTTP ${response.status} with an invalid response.`);
      }
      if (!response.ok || (typeof body?.error === 'string' && body.error.trim())) {
        return failure(typeof body?.error === 'string' && body.error.trim()
          ? body.error.slice(0, 300) : `The local trn server returned HTTP ${response.status}.`);
      }
      return { ok: true, body };
    } catch {
      return failure(connectionHelp);
    } finally {
      clearTimeout(timer);
    }
  }

  async function capabilities(base) {
    const result = await requestJson(base, '/capabilities', { method: 'GET' }, 10000);
    if (!result.ok) return result;
    const reply = result.body;
    if (reply?.ok !== true || reply.protocol !== 2 || typeof reply.model !== 'string' ||
        !reply.model.trim() || reply.model.length > 128 || !Array.isArray(reply.languages) ||
        !languages.every((lang) => reply.languages.includes(lang)) ||
        !Number.isSafeInteger(reply.maxChars) || reply.maxChars < 1) {
      return failure('The local trn server uses an incompatible protocol or returned invalid capabilities.');
    }
    return {
      ok: true, protocol: 2, model: reply.model, service: reply.service,
      languages, maxChars: Math.min(maxChars, reply.maxChars),
    };
  }

  async function configuredCapabilities() {
    try {
      const values = await api.storage.local.get(defaults);
      const base = settings(values).serverUrl;
      return await capabilities(base);
    } catch {
      return failure('Could not load the server address from extension settings.');
    }
  }

  api.runtime.onMessage.addListener((message, sender, respond) => {
    if (sender.id !== api.runtime.id || sender.tab || message?.trn !== 'test-connection') return;
    configuredCapabilities().then(respond, () => respond(failure(connectionHelp)));
    return true;
  });

  api.runtime.onConnect.addListener((client) => {
    const tabId = client.sender?.tab?.id;
    if (client.name !== 'trn-page' || !Number.isInteger(tabId) || client.sender?.frameId !== 0) {
      client.disconnect();
      return;
    }
    let closed = false;
    let current = null;
    let pendingCapabilities = null;
    let caps;
    let base;

    function respond(id, result) {
      if (closed) return;
      try { client.postMessage({ id, ...result }); } catch { close(); }
    }

    function close() {
      if (closed) return;
      closed = true;
      pendingCapabilities = null;
      current?.cancel();
    }

    client.onDisconnect.addListener(close);
    client.onMessage.addListener(async (message) => {
      const id = message?.id;
      if (closed || typeof id !== 'string' || id.length > 40) return;
      if (message.op === 'cancel') {
        if (pendingCapabilities === id) pendingCapabilities = null;
        if (current?.id === id) current.cancel();
        return;
      }
      if (message.op === 'capabilities') {
        if (pendingCapabilities) {
          respond(id, failure('A server check is already running.'));
          return;
        }
        pendingCapabilities = id;
        try {
          const values = await api.storage.local.get(defaults);
          base = normalizeServerUrl(values.serverUrl) ?? defaults.serverUrl;
          const result = await capabilities(base);
          if (closed || pendingCapabilities !== id) return;
          pendingCapabilities = null;
          caps = result.ok ? result : undefined;
          respond(id, result);
        } catch {
          if (closed || pendingCapabilities !== id) return;
          pendingCapabilities = null;
          caps = undefined;
          respond(id, failure('Could not load the server address from extension settings.'));
        }
        return;
      }
      if (message.op !== 'translate') return;
      const { text, source, target } = message;
      if (!caps || typeof text !== 'string' || !text.trim() || Array.from(text).length > caps.maxChars ||
          !['auto', ...caps.languages].includes(source) || !caps.languages.includes(target)) {
        respond(id, failure('Invalid translation request.'));
        return;
      }
      if (startedTabs.has(tabId)) {
        respond(id, failure('A translation is already running for this tab.'));
        return;
      }

      const controller = new AbortController();
      let finished = false;
      const job = {
        id,
        cancel() {
          if (finished) return;
          controller.abort();
          finish(failure('Translation canceled.'));
        },
      };
      current = job;
      startedTabs.set(tabId, job);
      const timer = setTimeout(() => {
        if (!finished) {
          controller.abort();
          finish(failure('Local translation timed out. Check that the trn server is running.'));
        }
      }, 90000);

      function finish(result) {
        if (finished) return;
        finished = true;
        if (current === job) current = null;
        if (startedTabs.get(tabId) === job) startedTabs.delete(tabId);
        clearTimeout(timer);
        respond(id, result);
      }

      try {
        const response = await fetch(`${base}/translate`, {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ text, source_lang: source, target_lang: target }),
          signal: controller.signal,
          credentials: 'omit',
        });
        let body;
        try { body = await response.json(); } catch {
          finish(failure(`The local trn server returned HTTP ${response.status} with an invalid response.`));
          return;
        }
        if (!response.ok || (typeof body?.error === 'string' && body.error.trim())) {
          finish(failure(typeof body?.error === 'string' && body.error.trim()
            ? body.error.slice(0, 300) : `The local trn server returned HTTP ${response.status}.`));
          return;
        }
        if (typeof body?.translation !== 'string' || !body.translation.trim() ||
            body.translation.length > 32768 || typeof body.model !== 'string' || body.model !== caps.model) {
          finish(failure('The local trn server returned an invalid translation response.'));
          return;
        }
        finish({ ok: true, text: body.translation, model: body.model });
      } catch {
        if (!finished) finish(failure(connectionHelp));
      } finally {
        clearTimeout(timer);
      }
    });
  });
})();
