/* Shared popup, background and minimal all-tabs selection shortcut settings. */
globalThis.Trn = (() => {
  const api = globalThis.browser ?? globalThis.chrome;
  const t = (key, ...values) => api.i18n.getMessage(key, values.map(String));
  const languages = ['zh', 'ja', 'en'];
  const maxChars = 700;
  const defaults = {
    source: 'auto', target: 'zh', serverUrl: 'http://127.0.0.1:47831', shortcut: 'Ctrl+Shift+Y',
  };

  function normalizeServerUrl(value) {
    if (typeof value !== 'string' || !value.trim()) return null;
    const text = value.trim();
    const match = /^http:\/\/(?:localhost|127\.0\.0\.1|\[::1\])(?::(\d+))?\/?$/i.exec(text);
    if (!match || (match[1] && (Number(match[1]) < 1 || Number(match[1]) > 65535))) return null;
    try { return new URL(text).origin; } catch { return null; }
  }

  function normalizeShortcut(value) {
    if (typeof value !== 'string') return null;
    const parts = value.split('+').map((part) => part.trim());
    if (parts.length < 2 || parts.some((part) => !part)) return null;
    const names = { ctrl: 'Ctrl', control: 'Ctrl', alt: 'Alt', shift: 'Shift', meta: 'Meta', command: 'Meta', cmd: 'Meta' };
    const modifiers = [];
    let key = '';
    for (const part of parts) {
      const modifier = names[part.toLowerCase()];
      if (modifier) {
        if (modifiers.includes(modifier)) return null;
        modifiers.push(modifier);
      } else if (!key) key = part.length === 1 ? part.toUpperCase() : part;
      else return null;
    }
    if (!key || !modifiers.length || ['Control', 'Alt', 'Shift', 'Meta'].includes(key)) return null;
    return [...modifiers.sort((a, b) => ['Ctrl', 'Alt', 'Shift', 'Meta'].indexOf(a) - ['Ctrl', 'Alt', 'Shift', 'Meta'].indexOf(b)), key].join('+');
  }

  function sourceForText(source, text, languageTag = '') {
    if (source !== 'auto') return source;
    const language = String(languageTag).toLowerCase().split(/[-_]/)[0];
    if ((language === 'zh' || language === 'ja') && /\p{Script=Han}/u.test(text) &&
        /^[\p{Script=Han}\p{P}\p{N}\s]+$/u.test(text)) return language;
    return source;
  }

  function settings(values = {}) {
    return {
      source: ['auto', ...languages].includes(values.source) ? values.source : defaults.source,
      target: languages.includes(values.target) ? values.target : defaults.target,
      serverUrl: normalizeServerUrl(values.serverUrl) ?? defaults.serverUrl,
      shortcut: normalizeShortcut(values.shortcut) ?? defaults.shortcut,
    };
  }

  return { api, t, languages, maxChars, defaults, settings, normalizeServerUrl, normalizeShortcut, sourceForText };
})();
