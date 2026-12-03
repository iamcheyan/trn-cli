/* Chrome loads this as a classic worker; Firefox loads shared.js first. */
if (!globalThis.Trn) importScripts('shared.js');

(() => {
  const { api, host, languages, maxChars } = Trn;
  const unavailable = 'Local trn bridge unavailable. Check its installation and browser registration.';
  const failure = (error) => ({ ok: false, error });
  const startedTabs = new Map();

  function bridgeError(reply) {
    return failure(typeof reply.error === 'string' && reply.error.trim()
      ? reply.error.slice(0, 300) : 'The local trn bridge reported an error.');
  }

  async function capabilities() {
    let timer;
    try {
      const reply = await Promise.race([
        api.runtime.sendNativeMessage(host, { op: 'capabilities' }),
        new Promise((_, reject) => { timer = setTimeout(() => reject(new Error()), 10000); }),
      ]);
      if (reply?.ok === false) return bridgeError(reply);
      if (reply?.ok !== true || reply.protocol !== 1 || typeof reply.model !== 'string' ||
          !reply.model || reply.model.length > 128 || !Array.isArray(reply.languages) ||
          !languages.every((lang) => reply.languages.includes(lang)) ||
          !Number.isSafeInteger(reply.maxChars) || reply.maxChars < 1) {
        return failure('The local trn bridge uses an incompatible protocol.');
      }
      return { ok: true, protocol: 1, model: reply.model, languages, maxChars: Math.min(maxChars, reply.maxChars) };
    } catch {
      return failure(unavailable);
    } finally {
      clearTimeout(timer);
    }
  }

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

    function respond(id, result) {
      if (closed) return;
      try { client.postMessage({ id, ...result }); } catch { close(); }
    }

    function close() {
      if (closed) return;
      closed = true;
      pendingCapabilities = null;
      current?.finish(failure('Translation canceled.'));
    }

    client.onDisconnect.addListener(close);
    client.onMessage.addListener(async (message) => {
      const id = message?.id;
      if (closed || typeof id !== 'string' || id.length > 40) return;
      if (message.op === 'cancel') {
        if (pendingCapabilities === id) pendingCapabilities = null;
        if (current?.id === id) current.finish(failure('Translation canceled.'));
        return;
      }
      if (message.op === 'capabilities') {
        if (pendingCapabilities) {
          respond(id, failure('A bridge check is already running.'));
          return;
        }
        pendingCapabilities = id;
        const result = await capabilities();
        if (closed || pendingCapabilities !== id) return;
        pendingCapabilities = null;
        caps = result.ok ? result : undefined;
        respond(id, result);
        return;
      }
      if (message.op !== 'translate') return;
      const { text, source, target, model } = message;
      if (!caps || typeof text !== 'string' || !text.trim() || text.length > 2 * caps.maxChars ||
          Array.from(text).length > caps.maxChars || model !== caps.model ||
          !['auto', ...caps.languages].includes(source) || !caps.languages.includes(target)) {
        respond(id, failure('Invalid translation request.'));
        return;
      }
      if (startedTabs.has(tabId)) {
        respond(id, failure('A translation is already running for this tab.'));
        return;
      }
      let native;
      try { native = api.runtime.connectNative(host); } catch {
        respond(id, failure(unavailable));
        return;
      }
      const job = { id, finish };
      current = job;
      startedTabs.set(tabId, job);
      const timer = setTimeout(() => finish(failure('Local translation timed out.')), 90000);

      function finish(result) {
        if (current !== job) return;
        current = null;
        startedTabs.delete(tabId);
        clearTimeout(timer);
        try { native.disconnect(); } catch { /* Already disconnected. */ }
        respond(id, result);
      }

      native.onMessage.addListener((reply) => {
        if (reply?.ok === false) finish(bridgeError(reply));
        else if (reply?.ok === true && typeof reply.text === 'string' && reply.text.trim() &&
                 reply.text.length <= 32768 && reply.model === model) {
          finish({ ok: true, text: reply.text, model });
        } else finish(failure('Invalid translation response from the local bridge.'));
      });
      native.onDisconnect.addListener(() => {
        // Reading lastError prevents an unchecked runtime error on Chromium.
        void api.runtime.lastError;
        finish(failure(unavailable));
      });
      try { native.postMessage({ op: 'translate', text, source, target, model }); } catch {
        finish(failure(unavailable));
      }
    });
  });
})();
