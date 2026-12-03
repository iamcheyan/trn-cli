(() => {
  if (globalThis.trnPageLoaded) return;
  globalThis.trnPageLoaded = true;

  const { api, defaults, settings, maxChars } = Trn;
  const owned = new WeakSet();
  const cache = new Map();
  let cacheSize = 0;
  let prefs;
  let ui;
  let session;
  let frame;
  let sequence = 0;

  let sheet;
  const shadowCSS = `
    button, .notice {
      box-sizing: border-box; font: 600 12px/1.35 system-ui, sans-serif;
      color: #fff; background: #174d45; border: 1px solid #d2e5de;
      border-radius: 8px; padding: 6px 9px; box-shadow: 0 2px 9px #0003;
    }
    button { cursor: pointer; pointer-events: auto; }
    button:focus-visible { outline: 2px solid #157b67; outline-offset: 2px; }
    button[aria-expanded=true] { background: #112e29; }
    .edge { display: flex; gap: 4px; position: fixed; pointer-events: none; }
    .edge[data-edge=right] { right: 5px; top: 50%; transform: translateY(-50%); }
    .edge[data-edge=left] { left: 5px; top: 50%; transform: translateY(-50%); }
    .edge[data-edge=top] { top: 5px; left: 50%; transform: translateX(-50%); }
    .edge[data-edge=bottom] { bottom: 5px; left: 50%; transform: translateX(-50%); }
    .notice { position: fixed; bottom: 42px; right: 8px; max-width: min(310px, 90vw); }
    .notice:empty { display: none; }
    .unit { position: fixed; padding: 2px 5px; min-width: 25px; min-height: 23px; }
    .translation { white-space: pre-wrap; overflow-wrap: anywhere; margin-block: .3em .6em; }
    [hidden] { display: none !important; }
  `;

  function element(tag, className, text) {
    const el = document.createElement(tag);
    if (className) el.className = className;
    if (text) el.textContent = text;
    return el;
  }

  function shadowHost(floating) {
    const host = element('trn-local-translation');
    owned.add(host);
    host.style.setProperty('all', 'initial', 'important');
    host.style.setProperty('display', 'block', 'important');
    if (floating) {
      for (const [name, value] of Object.entries({ position: 'fixed', inset: '0', 'z-index': '2147483647', 'pointer-events': 'none' })) {
        host.style.setProperty(name, value, 'important');
      }
    }
    const root = host.attachShadow({ mode: 'closed' });
    try {
      if (sheet === undefined) {
        sheet = new CSSStyleSheet();
        sheet.replaceSync(shadowCSS);
      }
      if (sheet) root.adoptedStyleSheets = [sheet];
    } catch {
      // Firefox ESR's content-script Xray wrapper may reject the assignment.
      sheet = null;
    }
    if (!sheet) root.append(element('style', '', shadowCSS));
    return { host, root };
  }

  function button(label, className, click) {
    const el = element('button', className, label);
    el.type = 'button';
    // Page scripts can lay out the host but cannot trigger a native request with synthetic clicks.
    el.addEventListener('click', (event) => { if (event.isTrusted) click(); });
    return el;
  }

  function setNotice(text) {
    if (ui) ui.notice.textContent = text;
  }

  function enable() {
    if (ui?.host.isConnected) return;
    if (ui) disable();
    const { host, root } = shadowHost(true);
    const edge = element('div', 'edge');
    const start = button('trn', '', startSession);
    start.title = 'Translate this view';
    start.setAttribute('aria-label', 'Translate visible text with trn');
    const stop = button('×', '', () => stopSession('Translation stopped.'));
    stop.title = 'Stop translation';
    stop.setAttribute('aria-label', stop.title);
    stop.hidden = true;
    const notice = element('div', 'notice');
    notice.setAttribute('role', 'status');
    edge.append(start, stop);
    root.append(edge, notice);
    edge.dataset.edge = prefs.edge;
    document.documentElement.append(host);
    ui = { host, root, edge, stop, notice };
  }

  function hideEntry(entry) {
    entry.invalid = true;
    entry.button.remove();
    entry.output?.host.remove();
  }

  function stopSession(notice = '') {
    const old = session;
    session = null;
    if (old) {
      old.observer.disconnect();
      for (const entry of old.entries) hideEntry(entry);
      old.pending?.resolve({ ok: false, error: 'Translation canceled.' });
      old.pending = null;
      try { old.port.disconnect(); } catch { /* The port has already closed. */ }
    }
    if (frame !== undefined) cancelAnimationFrame(frame);
    frame = undefined;
    if (ui) ui.stop.hidden = true;
    setNotice(notice);
  }

  function disable() {
    stopSession();
    ui?.host.remove();
    ui = null;
    cache.clear();
    cacheSize = 0;
  }

  function request(run, operation, entry) {
    const id = String(++sequence);
    const result = new Promise((resolve) => { run.pending = { id, entry, resolve }; });
    try { run.port.postMessage({ id, ...operation }); } catch {
      run.pending.resolve({ ok: false, error: 'Connection to the extension stopped.' });
      run.pending = null;
    }
    return result;
  }

  function cancelEntry(run, entry) {
    if (run.pending?.entry !== entry) return;
    try { run.port.postMessage({ op: 'cancel', id: run.pending.id }); } catch { /* Disconnected. */ }
  }

  function refresh() {
    const run = session;
    if (!run) return;
    if (!ui.host.isConnected || run.url !== location.href || document.hidden) {
      stopSession();
      return;
    }
    const occupied = [];
    for (const entry of run.entries) {
      if (entry.invalid) continue;
      const { changed, rects } = TrnSnapshot.locate(entry, owned);
      if (changed || (!rects && ['queued', 'working'].includes(entry.state))) {
        hideEntry(entry);
        cancelEntry(run, entry);
        continue;
      }
      entry.button.hidden = !rects;
      if (!rects) continue;
      const anchor = rects.at(-1);
      const viewport = window.visualViewport;
      const width = Math.min(document.documentElement.clientWidth,
        (viewport?.offsetLeft ?? 0) + (viewport?.width ?? innerWidth));
      const height = Math.min(document.documentElement.clientHeight,
        (viewport?.offsetTop ?? 0) + (viewport?.height ?? innerHeight));
      const left = Math.max(viewport?.offsetLeft ?? 0, Math.min(width - 32, Math.max(...rects.map((rect) => rect.right)) + 5));
      let top = Math.max(viewport?.offsetTop ?? 0, Math.min(height - 23, anchor.top));
      // Several sentences may share a visual line. Stack their controls in reading order.
      while (occupied.some(([x, y]) => Math.abs(x - left) < 29 && Math.abs(y - top) < 23)) top += 24;
      if (top + 23 > height) {
        entry.button.hidden = true;
        continue;
      }
      occupied.push([left, top]);
      Object.assign(entry.button.style, { left: `${left}px`, top: `${top}px` });
    }
  }

  function scheduleRefresh() {
    if (session && frame === undefined) frame = requestAnimationFrame(() => { frame = undefined; refresh(); });
  }

  function renderEntry(entry, state, message = '') {
    entry.state = state;
    entry.message = message;
    const label = {
      queued: 'Queued', working: 'Translating', ready: 'Translation ready', error: 'Translation failed',
    }[state];
    entry.button.textContent = { queued: '…', working: '…', ready: '译', error: '!' }[state];
    entry.button.title = `${label} · show or hide`;
    entry.button.setAttribute('aria-label', `${label} for text ${entry.number}`);
    if (entry.output) {
      entry.output.text.textContent = message || `${label}…`;
      scheduleRefresh();
    }
  }

  function toggleOutput(entry) {
    refresh();
    if (!session || entry.invalid || entry.button.hidden) return;
    if (entry.output) {
      entry.output.host.remove();
      entry.output = null;
      entry.button.setAttribute('aria-expanded', 'false');
    } else {
      const { host, root } = shadowHost(false);
      const text = element('div', 'translation');
      text.lang = session.settings.target;
      text.setAttribute('role', 'status');
      const original = getComputedStyle(entry.block);
      for (const property of ['fontFamily', 'fontSize', 'fontWeight', 'fontStyle', 'lineHeight',
        'letterSpacing', 'color', 'direction', 'textAlign', 'writingMode']) {
        text.style[property] = original[property];
      }
      root.append(text);
      const inside = entry.block.matches('li,dt,dd,td,th,caption');
      const previous = session.entries.slice(0, entry.number - 1).reverse()
        .find((other) => other.block === entry.block && other.output);
      if (previous) previous.output.host.after(host);
      else if (inside) {
        const next = session.entries.find((other) => other.block === entry.block && other.output);
        if (next) next.output.host.before(host);
        else entry.block.append(host);
      } else entry.block.after(host);
      entry.output = { host, text };
      entry.button.setAttribute('aria-expanded', 'true');
      renderEntry(entry, entry.state, entry.message);
    }
    scheduleRefresh();
  }

  function cached(key) {
    const value = cache.get(key);
    if (value) {
      cache.delete(key);
      cache.set(key, value);
    }
    return value?.text;
  }

  function remember(key, text) {
    const bytes = 2 * (key.length + text.length);
    const previous = cache.get(key);
    if (previous) cacheSize -= previous.bytes;
    cache.delete(key);
    cache.set(key, { text, bytes });
    cacheSize += bytes;
    while (cache.size > 200 || cacheSize > 2 * 1024 * 1024) {
      const oldest = cache.keys().next().value;
      cacheSize -= cache.get(oldest).bytes;
      cache.delete(oldest);
    }
  }

  async function startSession() {
    const snapshot = TrnSnapshot.capture(prefs, maxChars, owned);
    stopSession();
    if (!snapshot.found.length) {
      setNotice('No complete text units fit in this view.');
      return;
    }
    let port;
    try { port = api.runtime.connect({ name: 'trn-page' }); } catch {
      setNotice('Connection to the extension stopped.');
      return;
    }
    const run = { port, entries: snapshot.found, settings: prefs, url: location.href, pending: null };
    session = run;
    ui.stop.hidden = false;
    for (const [index, entry] of run.entries.entries()) {
      entry.number = index + 1;
      entry.button = button('', 'unit', () => toggleOutput(entry));
      entry.button.setAttribute('aria-expanded', 'false');
      renderEntry(entry, 'queued');
      ui.root.append(entry.button);
    }
    port.onMessage.addListener((result) => {
      if (run.pending?.id !== result.id) return;
      const { resolve } = run.pending;
      run.pending = null;
      resolve(result);
    });
    port.onDisconnect.addListener(() => {
      void api.runtime.lastError;
      if (session === run && !run.complete) stopSession('Connection to the extension stopped. Click trn to retry.');
    });
    run.observer = new MutationObserver((records) => {
      if (records.some((record) => record.type !== 'childList' ||
        [...record.addedNodes, ...record.removedNodes].some((node) => !owned.has(node)))) scheduleRefresh();
      if (!ui?.host.isConnected || run.url !== location.href) stopSession();
    });
    run.observer.observe(document.documentElement, { subtree: true, childList: true, characterData: true, attributes: true });
    refresh();
    if (session !== run) return;
    setNotice('Connecting to the local trn bridge…');
    const caps = await request(run, { op: 'capabilities' });
    if (session !== run) return;
    if (!caps.ok) {
      stopSession(caps.error);
      return;
    }
    const modelNotice = `Local model: ${caps.model}`;
    setNotice(snapshot.limited ? `${modelNotice}. Scroll and click trn for the next view.` : modelNotice);
    const { target, mode } = run.settings;
    for (const entry of run.entries) {
      refresh();
      if (session !== run) return;
      if (entry.invalid) continue;
      if (Array.from(entry.text).length > caps.maxChars) {
        renderEntry(entry, 'error', 'This text exceeds the local model’s length limit.');
        continue;
      }
      const languageTag = entry.block.closest('[lang]')?.getAttribute('lang') ?? '';
      const source = Trn.sourceForText(run.settings.source, entry.text, languageTag);
      const key = JSON.stringify([caps.protocol, caps.model, source, target, mode, entry.text]);
      const saved = cached(key);
      if (saved) {
        renderEntry(entry, 'ready', saved);
        continue;
      }
      renderEntry(entry, 'working');
      const reply = await request(run, { op: 'translate', text: entry.text, source, target, model: caps.model }, entry);
      refresh();
      if (session !== run) return;
      if (entry.invalid) continue;
      if (reply.ok) remember(key, reply.text);
      renderEntry(entry, reply.ok ? 'ready' : 'error', reply.ok ? reply.text : reply.error);
    }
    run.complete = true;
    port.disconnect();
  }

  addEventListener('scroll', scheduleRefresh, true);
  addEventListener('resize', scheduleRefresh);
  window.visualViewport?.addEventListener('resize', scheduleRefresh);
  window.visualViewport?.addEventListener('scroll', scheduleRefresh);
  addEventListener('pagehide', () => stopSession());
  addEventListener('popstate', () => stopSession());
  addEventListener('hashchange', () => stopSession());
  window.navigation?.addEventListener('currententrychange', () => {
    if (session && session.url !== location.href) stopSession();
  });
  document.addEventListener('visibilitychange', () => { if (document.hidden) stopSession(); });
  api.storage.onChanged.addListener((changes, area) => {
    if (area !== 'local' || !prefs || !Object.keys(defaults).some((key) => key in changes)) return;
    const next = { ...prefs };
    for (const key of Object.keys(defaults)) if (changes[key]) next[key] = changes[key].newValue;
    const updated = settings(next);
    if (['source', 'target', 'mode'].some((key) => prefs[key] !== updated[key])) stopSession();
    prefs = updated;
    if (ui) ui.edge.dataset.edge = prefs.edge;
  });
  api.runtime.onMessage.addListener((message, sender, respond) => {
    if (sender.id !== api.runtime.id || sender.tab || !['enable', 'disable', 'status'].includes(message?.trn)) return;
    if (message.trn === 'enable') {
      api.storage.local.get(defaults).then((values) => {
        prefs = settings(values);
        enable();
        respond({ enabled: true });
      }).catch(() => respond({ enabled: false, error: 'Could not enable translation on this page.' }));
      return true;
    }
    if (message.trn === 'disable') disable();
    if (ui && !ui.host.isConnected) disable();
    respond({ enabled: Boolean(ui) });
  });
})();
