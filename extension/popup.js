(() => {
  const { api, defaults, settings } = Trn;
  const fields = Object.keys(defaults);
  const toggle = document.getElementById('toggle');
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
      try {
        await api.storage.local.set({ [input.id]: input.value });
        status.textContent = guidance;
      } catch {
        status.textContent = 'Could not save the setting.';
      }
    });
  }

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
