const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const test = require('node:test');
const vm = require('node:vm');
const { catalogs, i18n, locales } = require('./i18n-mock.cjs');

const read = (file) => readFileSync(join(__dirname, '..', file), 'utf8');

for (const [locale, languageTag] of Object.entries(locales)) {
  test(`${languageTag}: complete catalog and localized popup`, async () => {
    assert.deepEqual(Object.keys(catalogs[locale]).sort(), Object.keys(catalogs.en).sort());
    const messages = i18n(locale);
    for (const key of Object.keys(catalogs.en)) {
      const values = Object.hasOwn(catalogs.en[key], 'placeholders') ? ['example'] : [];
      const text = messages.getMessage(key, values);
      assert.ok(text.trim());
      assert.doesNotMatch(text, /\$\w+\$|\$\d/);
      if (values.length) assert.ok(text.includes(values[0]));
    }

    const html = read('popup.html');
    const elements = new Map();
    const localized = [...html.matchAll(/<[\w]+\b([^>]*\bdata-i18n="([^"]+)"[^>]*)>/g)].map(([, attrs, key]) => {
      const element = { dataset: { i18n: key } };
      const id = attrs.match(/\bid="([^"]+)"/)?.[1];
      if (id) elements.set(id, element);
      return element;
    });
    for (const id of ['source', 'target', 'serverUrl', 'shortcut', 'shortcutHelp', 'testConnection', 'status']) {
      assert.match(html, new RegExp(`id="${id}"`));
      const element = elements.get(id) || {};
      element.addEventListener = (type, fn) => { element[type] = fn; };
      elements.set(id, element);
    }
    const document = {
      documentElement: {}, querySelectorAll: () => localized, getElementById: (id) => elements.get(id),
    };
    const storageWrites = [];
    const api = {
      i18n: messages,
      storage: { local: { get: async (defs) => ({ ...defs, target: 'ja' }), set: async (item) => storageWrites.push(item) } },
      runtime: { sendMessage: async (request) => request.trn === 'set-shortcut'
        ? { ok: true, shortcut: request.shortcut } : { ok: true, model: '<local-model>' } },
    };
    const context = vm.createContext({ chrome: api, document, URL });
    for (const file of ['shared.js', 'popup.js']) vm.runInContext(read(file), context, { filename: file });
    await new Promise((resolve) => setImmediate(resolve));

    assert.equal(document.documentElement.lang, languageTag);
    assert.equal(elements.get('target').value, 'ja');
    assert.equal(elements.get('testConnection').textContent, { en: 'Test connection', ja: '接続をテスト', zh_CN: '测试连接' }[locale]);
    for (const { dataset, textContent } of localized) assert.equal(textContent, messages.getMessage(dataset.i18n));

    const status = elements.get('status');
    const shortcut = elements.get('shortcut');
    shortcut.value = 'T';
    await shortcut.change();
    assert.equal(status.textContent, messages.getMessage('invalidShortcut', ['Ctrl+Shift+Y']));
    shortcut.value = 'alt+shift+t';
    await shortcut.change();
    assert.equal(status.textContent, messages.getMessage('shortcutSet', ['Alt+Shift+T']));
    assert.equal(storageWrites.at(-1).shortcut, 'Alt+Shift+T');

    const button = elements.get('testConnection');
    const connection = button.click();
    assert.equal(button.disabled, true);
    assert.equal(status.textContent, messages.getMessage('connecting'));
    await connection;
    assert.equal(button.disabled, false);
    assert.equal(status.textContent, messages.getMessage('connectionSuccess', ['<local-model>']));
    elements.get('serverUrl').value = 'https://example.com/';
    await button.click();
    assert.equal(status.textContent, messages.getMessage('invalidServerUrl', ['http://127.0.0.1:47831']));
  });
}
