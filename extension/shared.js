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

  // Both browsers support promises on these APIs at the minimum versions in build.py.
  return { api, languages, maxChars, defaults, settings, host: 'com.trn.bridge' };
})();
