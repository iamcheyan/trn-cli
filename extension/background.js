/* Background service for Chrome, Edge, and Firefox. */
if (!globalThis.Trn) importScripts('shared.js');

(() => {
  const { api, t, defaults, settings, languages, maxChars, sourceForText } = Trn;
  const failure = (error) => ({ ok: false, error });

  async function requestJson(base, path, options = {}, timeoutMs = 10000) {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), timeoutMs);
    try {
      const response = await fetch(`${base}${path}`, { ...options, signal: controller.signal,
        credentials: 'omit', redirect: 'error' });
      if (!response.ok) return failure(t('serverHttpError', response.status));
      let body;
      try { body = await response.json(); } catch { return failure(t('invalidServerResponse', response.status)); }
      if (typeof body?.error === 'string' && body.error.trim()) return failure(t('serverReportedError'));
      return { ok: true, body };
    } catch { return failure(t('connectionHelp')); }
    finally { clearTimeout(timer); }
  }

  async function beginInlineTranslation(tabId) {
    const id = crypto.randomUUID();
    const [result] = await api.scripting.executeScript({ target: { tabId }, func: (runId, labels, uiLanguage) => {
      const selection = getSelection();
      const selected = selection?.toString().trim() ?? '';
      const range = selection?.rangeCount ? selection.getRangeAt(0) : null;
      const anchor = range?.commonAncestorContainer.nodeType === Node.ELEMENT_NODE
        ? range.commonAncestorContainer : range?.commonAncestorContainer.parentElement;
      if (!selected || !anchor || anchor.closest('input,textarea,select,button,[contenteditable],[role="textbox"]')) {
        return { error: labels.emptySelection };
      }
      let block = anchor.closest('p,li,blockquote,pre,h1,h2,h3,h4,h5,h6,figcaption');
      if (!block) {
        let candidate = anchor;
        while (candidate && candidate !== document.body) {
          const display = getComputedStyle(candidate).display;
          if (display !== 'inline' && display !== 'contents' && !['MAIN','ARTICLE','SECTION','NAV','ASIDE','HEADER','FOOTER'].includes(candidate.tagName)) {
            block = candidate;
            break;
          }
          candidate = candidate.parentElement;
        }
      }
      block ??= anchor;
      const text = (block.innerText ?? block.textContent ?? '').trim();
      if (!text) return { error: labels.emptySelection };
      const languageTag = block.closest('[lang]')?.getAttribute('lang') ?? document.documentElement.lang ?? '';
      let runs = window.__trnTranslationRuns;
      if (!runs) window.__trnTranslationRuns = runs = new WeakMap();
      const prior = runs.get(block);
      prior?.host.remove(); prior?.panel.remove();

      const rect = block.getBoundingClientRect();
      const host = document.createElement('span');
      host.dataset.trnTranslationControl = runId;
      host.lang = uiLanguage;
      Object.assign(host.style, { all: 'initial', position: 'absolute', zIndex: '2147483647',
        left: `${Math.max(scrollX + 4, Math.min(scrollX + innerWidth - 36, rect.right + scrollX + 5))}px`,
        top: `${rect.top + scrollY + Math.max(0, (rect.height - 28) / 2)}px` });
      const shadow = host.attachShadow({ mode: 'open' });
      const style = document.createElement('style');
      style.textContent = '@keyframes trn-spin{to{transform:rotate(360deg)}}button{all:initial;display:grid;place-items:center;width:28px;height:28px;border-radius:50%;background:Canvas;color:CanvasText;box-shadow:0 1px 5px #0005;font:18px/1 system-ui;cursor:pointer}button:focus-visible{outline:2px solid Highlight;outline-offset:2px}.spinner{width:15px;height:15px;border:2px solid currentColor;border-right-color:transparent;border-radius:50%;animation:trn-spin .8s linear infinite}';
      const button = document.createElement('button');
      button.type = 'button'; button.setAttribute('aria-label', labels.progress); button.title = labels.progress;
      const spinner = document.createElement('span'); spinner.className = 'spinner'; spinner.setAttribute('aria-hidden', 'true');
      button.append(spinner); shadow.append(style, button); document.documentElement.append(host);

      const panel = document.createElement('div');
      panel.dataset.trnTranslationText = runId; panel.hidden = true; panel.lang = uiLanguage;
      const original = getComputedStyle(block);
      for (const property of ['font-family','font-size','font-weight','font-style','line-height','letter-spacing','text-align','text-indent','color','direction']) {
        panel.style.setProperty(property, original.getPropertyValue(property));
      }
      panel.dataset.trnDisplay = ['LI', 'TD', 'TH', 'DT', 'DD'].includes(block.tagName) || original.display === 'inline' ? 'block' : original.display;
      panel.style.setProperty('display', 'none');
      panel.style.setProperty('margin-block', '0.35em 0.8em');
      panel.style.setProperty('white-space', 'pre-wrap');
      panel.style.setProperty('overflow-wrap', 'anywhere');
      panel.style.setProperty('border-inline-start', '2px solid currentColor');
      panel.style.setProperty('padding-inline-start', '0.7em');
      if (['LI', 'TD', 'TH', 'DT', 'DD'].includes(block.tagName)) block.append(panel);
      else block.after(panel);
      button.addEventListener('click', () => {
        if (!panel.dataset.ready) return;
        panel.hidden = !panel.hidden;
        panel.style.setProperty('display', panel.hidden ? 'none' : panel.dataset.trnDisplay);
        button.textContent = panel.hidden ? '▸' : '▾';
        button.setAttribute('aria-expanded', String(!panel.hidden));
        button.setAttribute('aria-label', panel.hidden ? labels.showTranslation : labels.hideTranslation);
        button.title = panel.hidden ? labels.showTranslation : labels.hideTranslation;
      });
      runs.set(block, { id: runId, host, panel });
      return { id: runId, text, languageTag };
    }, args: [id, { emptySelection: t('emptySelection'), progress: t('translationProgress'),
      showTranslation: t('showTranslation'), hideTranslation: t('hideTranslation') }, t('uiLanguage')] });
    return result?.result ?? {};
  }

  async function finishInlineTranslation(tabId, id, text, error = '') {
    try {
      await api.scripting.executeScript({ target: { tabId }, func: (runId, result, failureText, labels) => {
        const control = document.querySelector(`[data-trn-translation-control="${CSS.escape(runId)}"]`);
        const panel = document.querySelector(`[data-trn-translation-text="${CSS.escape(runId)}"]`);
        if (!control || !panel) return;
        const button = control.shadowRoot?.querySelector('button');
        if (!button) return;
        if (failureText) {
          panel.textContent = failureText; panel.hidden = false; panel.style.setProperty('display', panel.dataset.trnDisplay); panel.dataset.ready = 'true';
          button.textContent = '!'; button.setAttribute('aria-label', failureText); button.title = failureText;
          button.setAttribute('aria-expanded', 'true'); return;
        }
        panel.textContent = result; panel.dataset.ready = 'true'; panel.hidden = false;
        panel.style.setProperty('display', panel.dataset.trnDisplay);
        button.textContent = '▾'; button.setAttribute('aria-expanded', 'true');
        button.setAttribute('aria-label', labels.hideTranslation); button.title = labels.hideTranslation;
      }, args: [id, text, error, { showTranslation: t('showTranslation'), hideTranslation: t('hideTranslation') }] });
    } catch {}
  }

  async function translateSelection(tabId) {
    let captured;
    try { captured = await beginInlineTranslation(tabId); }
    catch { return failure(t('restrictedPage')); }
    if (captured.error) return failure(captured.error);
    const { id, text, languageTag } = captured;

    try {
      const values = settings(await api.storage.local.get(defaults));
      const capsResult = await requestJson(values.serverUrl, '/capabilities');
      if (!capsResult.ok) { await finishInlineTranslation(tabId, id, '', capsResult.error); return capsResult; }
      const caps = capsResult.body;
      if (caps?.ok !== true || caps.protocol !== 2 || typeof caps.model !== 'string' || !caps.model.trim() ||
          !Array.isArray(caps.languages) || !languages.every((lang) => caps.languages.includes(lang)) ||
          !Number.isSafeInteger(caps.maxChars) || caps.maxChars < 1) {
        const error = t('incompatibleCapabilities');
        await finishInlineTranslation(tabId, id, '', error); return failure(error);
      }
      const limit = Math.min(maxChars, caps.maxChars);
      if (Array.from(text).length > limit) {
        const error = t('selectionTooLong', limit);
        await finishInlineTranslation(tabId, id, '', error); return failure(error);
      }
      const source = sourceForText(values.source, text, languageTag ?? '');
      const result = await requestJson(values.serverUrl, '/translate', {
        method: 'POST', headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ text, source_lang: source, target_lang: values.target }),
      }, 90000);
      if (!result.ok) { await finishInlineTranslation(tabId, id, '', result.error); return result; }
      if (typeof result.body?.translation !== 'string' || !result.body.translation.trim() ||
          typeof result.body.model !== 'string' || result.body.model !== caps.model) {
        const error = t('invalidTranslation');
        await finishInlineTranslation(tabId, id, '', error); return failure(error);
      }
      await finishInlineTranslation(tabId, id, result.body.translation);
      return { ok: true, model: result.body.model };
    } catch {
      const error = t('settingsError');
      await finishInlineTranslation(tabId, id, '', error); return failure(error);
    }
  }

  const menuId = 'trn-translate-selection';
  async function ensureContextMenu() {
    try {
      await api.contextMenus.update(menuId, { title: t('translateSelection') });
    } catch {
      try { api.contextMenus.create({ id: menuId, title: t('translateSelection'), contexts: ['selection'] }); } catch {}
    }
  }
  api.runtime.onInstalled.addListener(async () => {
    try { await api.contextMenus.removeAll(); } catch {}
    await ensureContextMenu();
  });
  api.runtime.onStartup.addListener(ensureContextMenu);
  void ensureContextMenu();
  api.contextMenus.onClicked.addListener((info, tab) => {
    if (info.menuItemId === menuId && Number.isInteger(tab?.id)) void translateSelection(tab.id);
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
    } catch { return failure(t('shortcutError')); }
  }

  api.runtime.onMessage.addListener((message, sender, respond) => {
    if (sender.id !== api.runtime.id || sender.tab) return;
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
