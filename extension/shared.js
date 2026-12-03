/* Loaded by the popup, content script, and both kinds of background page. */
globalThis.Trn = (() => {
  const api = globalThis.browser ?? globalThis.chrome;
  const languages = ['zh', 'ja', 'en'];
  const maxChars = 700;
  const defaults = { source: 'auto', target: 'zh', mode: 'paragraph', edge: 'right' };

  function settings(values = {}) {
    return {
      source: ['auto', ...languages].includes(values.source) ? values.source : defaults.source,
      target: languages.includes(values.target) ? values.target : defaults.target,
      mode: values.mode === 'sentence' ? 'sentence' : defaults.mode,
      edge: ['left', 'right', 'top', 'bottom'].includes(values.edge) ? values.edge : defaults.edge,
    };
  }

  function sourceForText(source, text, languageTag) {
    if (source !== 'auto') return source;
    const language = languageTag.toLowerCase().split('-')[0];
    // Han-only text is shared by Chinese and Japanese. Kana and Latin text
    // still go through the bridge's detector, including on multilingual pages.
    if ((language === 'zh' || language === 'ja') &&
        /\p{Script=Han}/u.test(text) && /^[\p{Script=Han}\p{P}\p{N}\s]+$/u.test(text)) {
      return language;
    }
    return source;
  }

  // Both browsers support promises on these APIs at the minimum versions in build.py.
  return { api, languages, maxChars, defaults, settings, sourceForText, host: 'com.trn.bridge' };
})();
