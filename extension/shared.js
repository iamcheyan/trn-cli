/* Loaded by the popup, content script, and both kinds of background page. */
globalThis.Trn = (() => {
  const api = globalThis.browser ?? globalThis.chrome;
  const languages = ['zh', 'ja', 'en'];
  const maxChars = 700;
  const defaults = { source: 'auto', target: 'zh', mode: 'paragraph', edge: 'right', serverUrl: 'http://127.0.0.1:47831' };
  function normalizeServerUrl(value) {
    if (typeof value !== 'string' || !value.trim()) return null;
    const match = /^http:\/\/(?:localhost|127\.0\.0\.1|\[::1\])(?::(\d+))?\/?$/i.exec(value.trim());
    if (!match || (match[1] && (Number(match[1]) < 1 || Number(match[1]) > 65535))) return null;
    try {
      const url = new URL(value.trim());
      return url.origin;
    } catch { return null; }
  }
  function settings(values = {}) {
    return {
      source: ['auto', ...languages].includes(values.source) ? values.source : defaults.source,
      target: languages.includes(values.target) ? values.target : defaults.target,
      mode: values.mode === 'sentence' ? 'sentence' : defaults.mode,
      edge: ['left', 'right', 'top', 'bottom'].includes(values.edge) ? values.edge : defaults.edge,
      serverUrl: normalizeServerUrl(values.serverUrl) ?? defaults.serverUrl,
    };
  }
  function sourceForText(source, text, languageTag) {
    if (source !== 'auto') return source;
    const language = languageTag.toLowerCase().split('-')[0];
    if ((language === 'zh' || language === 'ja') &&
        /\p{Script=Han}/u.test(text) && /^[\p{Script=Han}\p{P}\p{N}\s]+$/u.test(text)) return language;
    return source;
  }
  return { api, languages, maxChars, defaults, settings, normalizeServerUrl, sourceForText };
})();
