(() => {
  const { api, defaults, settings, normalizeServerUrl, normalizeShortcut } = Trn;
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
    if (!value) { status.textContent = 'Enter a loopback HTTP URL, such as http://127.0.0.1:47831.'; return; }
    serverInput.value = value;
    await api.storage.local.set({ serverUrl: value });
  });
  shortcutInput.addEventListener('change', async () => {
    const shortcut = normalizeShortcut(shortcutInput.value);
    if (!shortcut) {
      status.textContent = 'Use modifiers such as Ctrl, Alt or Shift plus one key (for example Ctrl+Shift+Y).';
      return;
    }
    const result = await api.runtime.sendMessage({ trn: 'set-shortcut', shortcut });
    if (result?.ok) {
      await api.storage.local.set({ shortcut: result.shortcut });
      shortcutInput.value = result.shortcut;
      shortcutHelp.hidden = true;
      status.textContent = `Shortcut set to ${result.shortcut}.`;
    } else {
      shortcutHelp.href = location.protocol === 'moz-extension:' ? 'about:addons' : 'chrome://extensions/shortcuts';
      shortcutHelp.hidden = false;
      status.textContent = result?.error || 'Configure the shortcut in the browser extension settings.';
    }
  });
  testConnection.addEventListener('click', async () => {
    const serverUrl = normalizeServerUrl(serverInput.value);
    if (!serverUrl) { status.textContent = 'Enter a loopback HTTP URL, such as http://127.0.0.1:47831.'; return; }
    testConnection.disabled = true;
    status.textContent = 'Connecting to local trn…';
    try {
      serverInput.value = serverUrl;
      await api.storage.local.set({ serverUrl });
      const reply = await api.runtime.sendMessage({ trn: 'test-connection' });
      status.textContent = reply?.ok ? `Connection successful · model: ${reply.model}` : reply?.error || 'Connection failed.';
    } catch { status.textContent = 'Connection failed. Run trn start and check the server URL.'; }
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
    } catch { status.textContent = 'Could not load translation settings.'; }
  })();
})();
