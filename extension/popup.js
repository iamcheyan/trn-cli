(() => {
  const { api, defaults, settings } = Trn;
  const fields = Object.keys(defaults);
  const toggle = document.getElementById('toggle');
  const testConnection = document.getElementById('testConnection');
  const status = document.getElementById('status');
  const inputs = fields.map((field) => document.getElementById(field));
  const guidance = status.textContent;
  let tabId;
  let enabled = false;

  function updateToggle() {
    toggle.textContent = enabled ? 'Disable on this tab' : 'Enable on this tab';
  }

  for (const input of inputs) {
    input.addEventListener('change', async () => {
      const value = input.id === 'serverUrl' ? Trn.normalizeServerUrl(input.value) : input.value;
      if (input.id === 'serverUrl' && !value) {
        status.textContent = '请输入有效的本机 HTTP 地址，例如 http://127.0.0.1:47831。仅支持 localhost、127.0.0.1 或 [::1]，不能包含路径。';
        return;
      }
      try {
        if (input.id === 'serverUrl') input.value = value;
        await api.storage.local.set({ [input.id]: value });
        status.textContent = guidance;
      } catch {
        status.textContent = 'Could not save the setting.';
      }
    });
  }

  testConnection.addEventListener('click', async () => {
    const serverUrl = Trn.normalizeServerUrl(document.getElementById('serverUrl').value);
    if (!serverUrl) {
      status.textContent = '请输入有效的本机 HTTP 地址，例如 http://127.0.0.1:47831。仅支持 localhost、127.0.0.1 或 [::1]，不能包含路径。';
      return;
    }
    testConnection.disabled = true;
    status.textContent = '正在连接本地 trn 服务…';
    try {
      document.getElementById('serverUrl').value = serverUrl;
      await api.storage.local.set({ serverUrl });
      const reply = await api.runtime.sendMessage({ trn: 'test-connection' });
      status.textContent = reply?.ok ? `连接成功 · 模型：${reply.model}` : reply?.error || '连接测试失败。';
    } catch {
      status.textContent = '连接测试失败。请运行 trn start，并检查设置中的服务地址（默认 http://127.0.0.1:47831）。';
    } finally {
      testConnection.disabled = false;
    }
  });

  toggle.addEventListener('click', async () => {
    toggle.disabled = true;
    try {
      if (!enabled) {
        await api.scripting.executeScript({
          target: { tabId }, files: ['shared.js', 'snapshot.js', 'content.js'],
        });
      }
      const reply = await api.tabs.sendMessage(tabId, { trn: enabled ? 'disable' : 'enable' });
      enabled = reply?.enabled === true;
      if (reply?.error) status.textContent = reply.error;
      else status.textContent = enabled ? 'Use the edge button on the page to translate this view.' : guidance;
      updateToggle();
    } catch {
      status.textContent = 'This tab does not allow translation. Try a regular web page.';
    } finally {
      toggle.disabled = false;
    }
  });

  (async () => {
    inputs.forEach((input) => { input.disabled = true; });
    try {
      const values = settings(await api.storage.local.get(defaults));
      inputs.forEach((input) => { input.value = values[input.id]; });
      const [tab] = await api.tabs.query({ active: true, currentWindow: true });
      tabId = tab?.id;
      if (!Number.isInteger(tabId)) return;
      const reply = await api.tabs.sendMessage(tabId, { trn: 'status' }).catch(() => null);
      enabled = reply?.enabled === true;
      updateToggle();
      toggle.disabled = false;
    } catch {
      status.textContent = 'Could not load translation settings for this tab.';
    } finally {
      inputs.forEach((input) => { input.disabled = false; });
    }
  })();
})();
