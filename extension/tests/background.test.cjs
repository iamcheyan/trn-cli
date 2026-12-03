const assert = require('node:assert/strict');
const { readFileSync, readdirSync } = require('node:fs');
const { join } = require('node:path');
const test = require('node:test');
const vm = require('node:vm');
const { i18n, locales } = require('./i18n-mock.cjs');

function event() {
  const listeners = [];
  return { addListener: (fn) => listeners.push(fn), emit: async (...args) => Promise.all(listeners.map((fn) => fn(...args))) };
}
const ok = (body, status = 200) => ({ ok: status >= 200 && status < 300, status, json: async () => body });
const caps = { ok: true, protocol: 2, model: 'local-model', languages: ['zh', 'ja', 'en'], maxChars: 700 };

function setup(fetchImpl, locale = 'en') {
  const onInstalled = event(), onStartup = event(), menuClicked = event(), message = event(), command = event();
  const executeCalls = [], requests = [], menuCreates = [], menuUpdates = [], shortcutUpdates = [];
  const browser = {
    i18n: i18n(locale),
    runtime: { id: 'ext', onInstalled, onStartup, onMessage: message },
    contextMenus: {
      removeAll: async () => {}, create: (item) => menuCreates.push(item), onClicked: menuClicked,
      update: async (id, item) => menuUpdates.push({ id, ...item }),
    },
    commands: { onCommand: command, update: async (item) => shortcutUpdates.push(item) },
    tabs: { query: async () => [{ id: 7 }] },
    storage: { local: { get: async (defs) => ({ ...defs, source: 'auto', target: 'ja' }) } },
    scripting: { executeScript: async (args) => {
      executeCalls.push(args);
      if (args.func.toString().includes('window.getSelection')) return [{ result: { text: 'Only selected words', languageTag: 'en', rect: { left: 20, top: 30, right: 90, bottom: 50 } } }];
      return [];
    } },
  };
  const context = vm.createContext({ browser, AbortController, URL,
    fetch(url, options) { requests.push({ url, options }); return fetchImpl(url, options); },
    setTimeout, clearTimeout });
  for (const file of ['shared.js', 'background.js']) vm.runInContext(readFileSync(join(__dirname, '..', file), 'utf8'), context, { filename: file });
  return { browser, executeCalls, requests, menuCreates, menuUpdates, onInstalled, onStartup, menuClicked, message, command, shortcutUpdates };
}

test('registers all-tabs context menu and translates only the selected text', async () => {
  const state = setup(async (url) => url.endsWith('/capabilities') ? ok(caps) : ok({ translation: '翻訳', model: 'local-model' }));
  await state.onInstalled.emit();
  assert.deepEqual(JSON.parse(JSON.stringify(state.menuCreates[0])), {
    id: 'trn-translate-selection', title: 'Translate selected text with trn', contexts: ['selection'],
  });
  await state.menuClicked.emit({ menuItemId: 'trn-translate-selection', selectionText: 'Only selected words' }, { id: 4 });
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(state.executeCalls.length, 2);
  assert.deepEqual(JSON.parse(state.requests.at(-1).options.body), {
    text: 'Only selected words', source_lang: 'auto', target_lang: 'ja',
  });
  assert.deepEqual(state.requests.map((request) => new URL(request.url).pathname), ['/capabilities', '/translate']);
  assert.equal(state.executeCalls[1].args[0], '翻訳');
  assert.match(state.executeCalls[1].func.toString(), /attachShadow/);
});

test('keyboard shortcut translates the active tab selection only', async () => {
  const state = setup(async (url) => url.endsWith('/capabilities') ? ok(caps) : ok({ translation: 'translated', model: 'local-model' }));
  await state.command.emit('translate-selection');
  await new Promise((resolve) => setImmediate(resolve));
  assert.deepEqual(JSON.parse(state.requests.at(-1).options.body), {
    text: 'Only selected words', source_lang: 'auto', target_lang: 'ja',
  });
  assert.equal(state.executeCalls.length, 2);
});

test('popup-configured shortcut updates the browser command', async () => {
  const state = setup(async () => ok(caps));
  let response;
  await state.message.emit({ trn: 'set-shortcut', shortcut: 'Alt+Shift+T' }, { id: 'ext' }, (value) => { response = value; });
  await new Promise((resolve) => setImmediate(resolve));
  assert.deepEqual(JSON.parse(JSON.stringify(response)), { ok: true, shortcut: 'Alt+Shift+T' });
  assert.deepEqual(JSON.parse(JSON.stringify(state.shortcutUpdates)), [{ name: 'translate-selection', shortcut: 'Alt+Shift+T' }]);
});

test('empty context-menu selection shows friendly feedback without calling the API', async () => {
  const state = setup(async () => { throw new Error('must not fetch'); });
  state.browser.scripting.executeScript = async (args) => {
    state.executeCalls.push(args);
    return [{ result: { text: '  ', rect: null, languageTag: '' } }];
  };
  await state.menuClicked.emit({ menuItemId: 'trn-translate-selection', selectionText: '' }, { id: 4 });
  await new Promise((resolve) => setImmediate(resolve));
  assert.equal(state.requests.length, 0);
  assert.equal(state.executeCalls[1].args[0], 'Select some text first.');
});

for (const [locale, languageTag] of Object.entries(locales)) {
  test(`${languageTag}: localized menu, translation and error toasts`, async () => {
    const model = 'local-model';
    let response = ok({ translation: '翻訳', model });
    const state = setup(async (url) => url.endsWith('/capabilities') ? ok({ ...caps, maxChars: 30 }) : response, locale);
    const { getMessage } = state.browser.i18n;
    await state.onInstalled.emit();
    await state.onStartup.emit();
    assert.equal(state.menuCreates[0].title, getMessage('translateSelection'));
    assert.equal(state.menuUpdates[0].title, getMessage('translateSelection'));

    async function toast(selectionText) {
      await state.menuClicked.emit({ menuItemId: 'trn-translate-selection', selectionText }, { id: 4 });
      await new Promise((resolve) => setImmediate(resolve));
      return state.executeCalls.at(-1).args;
    }
    const [translation, , title, closeLabel, uiLanguage] = await toast('Selected only');
    assert.equal(translation, '翻訳');
    assert.equal(title, getMessage('toastTitle'));
    assert.equal(closeLabel, getMessage('toastClose'));
    assert.equal(uiLanguage, languageTag);
    assert.equal((await toast('🙂'.repeat(31)))[0], getMessage('selectionTooLong', ['30']));
    response = ok({ error: 'Raw backend error' }, 422);
    assert.equal((await toast('Selected only'))[0], getMessage('serverHttpError', ['422']));
  });
}

test('manifests provide selection-only all-tabs behavior and the shared web icon', () => {
  const build = readFileSync(join(__dirname, '..', 'build.py'), 'utf8');
  assert.match(build, /'permissions': \['activeTab', 'scripting', 'storage', 'contextMenus'\]/);
  assert.match(build, /'commands': \{'translate-selection'/);
  assert.match(build, /'host_permissions': \['http:\/\/127\.0\.0\.1\/\*', 'http:\/\/localhost\/\*', 'http:\/\/\[::1\]\/\*'\]/);
  assert.doesNotMatch(build, /nativeMessaging|content_scripts|<all_urls>|selection\.js|content\.js|snapshot\.js|button position|Text units/i);
  const files = readdirSync(join(__dirname, '..'));
  assert.ok(!files.includes('content.js') && !files.includes('snapshot.js') && !files.includes('selection.js'));
  assert.ok(files.includes('icon-32.png') && files.includes('mark.svg'));
});
