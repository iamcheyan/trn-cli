(() => {
  const select = document.querySelector('#language');
  const routes = $routes;
  const locale = document.documentElement.lang;
  function remember(language) {
    try { localStorage.setItem('trn-language', language); }
    catch { /* Navigation works without storage. */ }
  }

  const languageLinks = document.querySelectorAll('.report-languages a');
  if (languageLinks.length) {
    function syncFragments() {
      for (const link of languageLinks) {
        link.href = routes[link.hreflang] + location.hash;
      }
    }
    syncFragments();
    window.addEventListener('hashchange', syncFragments);
    for (const link of languageLinks) {
      link.addEventListener('click', () => remember(link.hreflang));
    }
  } else if (select) {
    select.value = locale;
    select.closest('.locale').hidden = false;
    select.addEventListener('change', () => {
      remember(select.value);
      location.assign(routes[select.value] + location.hash);
    });
    window.addEventListener('pageshow', () => { select.value = locale; });
  }
  for (const link of document.querySelectorAll('.site-header .brand, .main-nav a:not([aria-current]), .footbar a[data-home]')) {
    link.addEventListener('click', () => remember(locale));
  }
})();
