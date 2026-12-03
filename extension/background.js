/* Background service for Chrome, Edge, and Firefox. */
if (!globalThis.Trn) importScripts('shared.js');

(() => {
  const { api, t, defaults, settings, languages, maxChars, sourceForText } = Trn;
  const failure = (error) => ({ ok: false, error });

  async function requestJson(base, path, options = {}, timeoutMs = 10000) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), timeoutMs);
    try {
      const response = await fetch(`${base}${path}`, { ...options, signal: controller.signal, credentials: 'omit', redirect: 'error' });
      let body;
      if (!response.ok) return failure(t('serverHttpError', response.status));
      try { body = await response.json(); } catch {
        return failure(t('invalidServerResponse', response.status));
      }
      if (typeof body?.error === 'string' && body.error.trim()) return failure(t('serverReportedError'));
      return { ok: true, body };
    } catch { return failure(t('connectionHelp')); }
    finally { clearTimeout(timer); }
  }

  async function captureSelection(tabId) {
    const [result] = await api.scripting.executeScript({ target: { tabId }, func: () => {
      const selection = window.getSelection();
      const range = selection?.rangeCount ? selection.getRangeAt(0) : null;
      const rect = range?.getBoundingClientRect();
      const languageTag = range?.commonAncestorContainer.parentElement?.closest('[lang]')?.getAttribute('lang') ??
        document.documentElement.lang ?? '';
      return { text: selection?.toString() ?? '', languageTag,
        rect: rect ? { left: rect.left, top: rect.top, right: rect.right, bottom: rect.bottom } : null };
    } });
    return result?.result ?? {};
  }

  async function show(tabId, message, rect, translated = false) {
    try {
      await api.scripting.executeScript({ target: { tabId }, func: (text, anchor, title, closeLabel, uiLanguage) => {
        document.getElementById('__trn_selection_toast__')?.remove();
        const host = document.createElement('div');
        host.id = '__trn_selection_toast__';
        host.lang = uiLanguage;
        Object.assign(host.style, { all: 'initial', position: 'fixed', zIndex: '2147483647',
          left: `${Math.max(8, Math.min(innerWidth - 368, anchor?.left ?? 16))}px`,
          top: `${Math.max(8, Math.min(innerHeight - 180, (anchor?.bottom ?? 16) + 8))}px` });
        const shadow = host.attachShadow({ mode: 'open' });
        const box = document.createElement('div');
        Object.assign(box.style, { all: 'initial', display: 'block', boxSizing: 'border-box', width: 'min(360px, calc(100vw - 24px))',
          padding: '12px 14px', borderRadius: '10px', background: '#173b35', color: 'white',
          boxShadow: '0 4px 20px #0006', font: '14px/1.5 system-ui,sans-serif', whiteSpace: 'pre-wrap', overflowWrap: 'anywhere' });
        const label = document.createElement('div'); label.textContent = title;
        label.style.cssText = 'font-weight:700;margin-bottom:5px';
        const content = document.createElement('div'); content.textContent = text;
        const close = document.createElement('button'); close.textContent = '×'; close.setAttribute('aria-label', closeLabel);
        close.style.cssText = 'all:unset;float:right;cursor:pointer;padding:0 0 4px 10px;font:20px/1 system-ui';
        close.addEventListener('click', () => host.remove());
        box.append(close, label, content); shadow.append(box); document.documentElement.append(host);
        setTimeout(() => host.remove(), 20000);
      }, args: [message, rect, translated ? t('toastTitle') : 'trn', t('toastClose'), t('uiLanguage')] });
    } catch {}
  }

  async function translateSelection(tabId, explicitText = '', rectHint = null, languageHint = '') {
    let captured = { rect: rectHint, languageTag: languageHint };
    if (!rectHint || !languageHint) {
      try { captured = { ...captured, ...await captureSelection(tabId) }; }
      catch {
        const error = t('restrictedPage');
        await show(tabId, error);
        return failure(error);
      }
    }
    const text = typeof explicitText === 'string' && explicitText.trim() ? explicitText : captured.text;
    const rect = captured.rect;
    if (typeof text !== 'string' || !text.trim()) {
      const error = t('emptySelection');
      await show(tabId, error, rect);
      return failure(error);
    }

    try {
      const values = settings(await api.storage.local.get(defaults));
      const capsResult = await requestJson(values.serverUrl, '/capabilities');
      if (!capsResult.ok) { await show(tabId, capsResult.error, rect); return capsResult; }
      const caps = capsResult.body;
      if (caps?.ok !== true || caps.protocol !== 2 || typeof caps.model !== 'string' || !caps.model.trim() ||
          !Array.isArray(caps.languages) || !languages.every((lang) => caps.languages.includes(lang)) ||
          !Number.isSafeInteger(caps.maxChars) || caps.maxChars < 1) {
        const error = t('incompatibleCapabilities');
        await show(tabId, error, rect);
        return failure(error);
      }
      const limit = Math.min(maxChars, caps.maxChars);
      if (Array.from(text).length > limit) {
        const error = t('selectionTooLong', limit);
        await show(tabId, error, rect);
        return failure(error);
      }
      const source = sourceForText(values.source, text, captured.languageTag ?? '');
      const result = await requestJson(values.serverUrl, '/translate', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text, source_lang: source, target_lang: values.target }),
      }, 90000);
      if (!result.ok) { await show(tabId, result.error, rect); return result; }
      if (typeof result.body?.translation !== 'string' || !result.body.translation.trim() ||
          typeof result.body.model !== 'string' || result.body.model !== caps.model) {
        const error = t('invalidTranslation');
        await show(tabId, error, rect);
        return failure(error);
      }
      await show(tabId, result.body.translation, rect, true);
      return { ok: true, model: result.body.model };
    } catch {
      const error = t('settingsError');
      await show(tabId, error, rect);
      return failure(error);
    }
  }

  const menuId = 'trn-translate-selection';
  api.runtime.onInstalled.addListener(async () => {
    try { await api.contextMenus.removeAll(); } catch {}
    api.contextMenus.create({ id: menuId, title: t('translateSelection'), contexts: ['selection'] });
  });
  api.runtime.onStartup.addListener(async () => {
    try { await api.contextMenus.update(menuId, { title: t('translateSelection') }); } catch {}
  });

  api.contextMenus.onClicked.addListener((info, tab) => {
    if (info.menuItemId === menuId && Number.isInteger(tab?.id)) {
      void translateSelection(tab.id, info.selectionText);
    }
  });

  api.commands.onCommand.addListener((command) => {
    if (command !== 'translate-selection') return;
    api.tabs.query({ active: true, lastFocusedWindow: true }).then(([tab]) => {
      if (Number.isInteger(tab?.id)) void translateSelection(tab.id);
    });
  });

  async function updateShortcut(value) {
    if (typeof value !== 'string') return failure(t('enterShortcut'));
    const shortcut = value.trim();
    if (!api.commands?.update) return failure(t('shortcutUnsupported'));
    try {
      await api.commands.update({ name: 'translate-selection', shortcut });
      return { ok: true, shortcut };
    } catch {
      return failure(t('shortcutError'));
    }
  }

  api.runtime.onMessage.addListener((message, sender, respond) => {
    if (sender.id !== api.runtime.id) return;
    if (sender.tab) return;
    if (message?.trn === 'set-shortcut') { updateShortcut(message.shortcut).then(respond); return true; }
    if (message?.trn === 'test-connection') {
      (async () => {
        try {
          const values = settings(await api.storage.local.get(defaults));
          const result = await requestJson(values.serverUrl, '/capabilities');
          if (!result.ok) return respond(result);
          const body = result.body;
          respond(body?.ok === true && body.protocol === 2 && typeof body.model === 'string'
            ? { ok: true, model: body.model } : failure(t('incompatibleProtocol')));
        } catch { respond(failure(t('settingsError'))); }
      })();
      return true;
    }
  });
})();
