(() => {
  const { api, t, defaults, settings, normalizeServerUrl, normalizeShortcut } = Trn;
  document.documentElement.lang = t('uiLanguage');
  for (const element of document.querySelectorAll('[data-i18n]')) {
    element.textContent = t(element.dataset.i18n);
  }
  const status = document.getElementById('status');
  const serverInput = document.getElementById('serverUrl');
  const shortcutInput = document.getElementById('shortcut');
  const shortcutHelp = document.getElementById('shortcutHelp');
  const testConnection = document.getElementById('testConnection');

  for (const id of ['source', 'target']) {
    document.getElementById(id).addEventListener('change', async (event) => {
      await api.storage.local.set({ [id]: event.target.value });
    });
  }
  serverInput.addEventListener('change', async () => {
    const value = normalizeServerUrl(serverInput.value);
    if (!value) { status.textContent = t('invalidServerUrl', defaults.serverUrl); return; }
    serverInput.value = value;
    await api.storage.local.set({ serverUrl: value });
  });
  shortcutInput.addEventListener('change', async () => {
    const shortcut = normalizeShortcut(shortcutInput.value);
    if (!shortcut) {
      status.textContent = t('invalidShortcut', defaults.shortcut);
      return;
    }
    const result = await api.runtime.sendMessage({ trn: 'set-shortcut', shortcut });
    if (result?.ok) {
      await api.storage.local.set({ shortcut: result.shortcut });
      shortcutInput.value = result.shortcut;
      shortcutHelp.hidden = true;
      status.textContent = t('shortcutSet', result.shortcut);
    } else {
      shortcutHelp.href = location.protocol === 'moz-extension:' ? 'about:addons' : 'chrome://extensions/shortcuts';
      shortcutHelp.hidden = false;
      status.textContent = result?.error || t('shortcutHelp');
    }
  });
  testConnection.addEventListener('click', async () => {
    const serverUrl = normalizeServerUrl(serverInput.value);
    if (!serverUrl) { status.textContent = t('invalidServerUrl', defaults.serverUrl); return; }
    testConnection.disabled = true;
    status.textContent = t('connecting');
    try {
      serverInput.value = serverUrl;
      await api.storage.local.set({ serverUrl });
      const reply = await api.runtime.sendMessage({ trn: 'test-connection' });
      status.textContent = reply?.ok ? t('connectionSuccess', reply.model) : reply?.error || t('connectionFailed');
    } catch { status.textContent = t('connectionHelp'); }
    finally { testConnection.disabled = false; }
  });

  (async () => {
    try {
      const values = settings(await api.storage.local.get(defaults));
      for (const id of ['source', 'target', 'serverUrl', 'shortcut']) document.getElementById(id).value = values[id];
      if (api.commands?.getAll) {
        const command = (await api.commands.getAll()).find((entry) => entry.name === 'translate-selection');
        if (command?.shortcut) shortcutInput.value = command.shortcut;
      }
    } catch { status.textContent = t('settingsError'); }
  })();
})();
