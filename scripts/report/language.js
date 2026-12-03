(() => {
  const links = document.querySelectorAll('.report-languages a');
  function preserveAnchor() {
    for (const link of links) link.hash = location.hash;
  }
  preserveAnchor();
  window.addEventListener('hashchange', preserveAnchor);

  for (const link of links) {
    link.addEventListener('click', () => {
      try { localStorage.setItem('trn-language', link.hreflang); }
      catch { /* Language links also work without storage. */ }
    });
  }
})();
