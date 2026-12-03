(() => {
  const select = document.querySelector('#language');
  const routes = $routes;
  const locale = document.documentElement.lang;
  select.value = locale;
  select.closest('.locale').hidden = false;

  function remember(language) {
    try { localStorage.setItem('trn-language', language); }
    catch { /* Navigation works without storage. */ }
  }

  select.addEventListener('change', () => {
    remember(select.value);
    location.assign(routes[select.value] + location.hash);
  });
  for (const link of document.querySelectorAll('.site-header .brand, .main-nav a:not([aria-current]), .footbar a[data-home]')) {
    link.addEventListener('click', () => remember(locale));
  }
  window.addEventListener('pageshow', () => { select.value = locale; });
})();
