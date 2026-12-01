(() => {
  'use strict';

  const root = document.documentElement;
  const system = matchMedia('(prefers-color-scheme: dark)');
  const key = 'trn-theme';
  const valid = value => value === 'dark' || value === 'light';
  try {
    const saved = localStorage.getItem(key);
    if (valid(saved)) root.dataset.theme = saved;
  } catch { /* CSS follows the system when storage is blocked. */ }

  document.addEventListener('DOMContentLoaded', () => {
    const button = document.querySelector('button.theme');
    if (!button) return;
    const isDark = () => root.dataset.theme ? root.dataset.theme === 'dark' : system.matches;
    const sync = () => button.setAttribute('aria-pressed', String(isDark()));
    button.addEventListener('click', () => {
      root.dataset.theme = isDark() ? 'light' : 'dark';
      sync();
      try { localStorage.setItem(key, root.dataset.theme); } catch { /* Still applies for this view. */ }
    });
    system.addEventListener('change', sync);
    window.addEventListener('storage', event => {
      if (event.storageArea !== localStorage || (event.key !== key && event.key !== null)) return;
      if (valid(event.newValue)) root.dataset.theme = event.newValue;
      else delete root.dataset.theme;
      sync();
    });
    sync();
    button.hidden = false;
  });
})();
