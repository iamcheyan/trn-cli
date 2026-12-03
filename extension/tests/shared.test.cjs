const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

const context = vm.createContext({ URL });
vm.runInContext(readFileSync(join(__dirname, '..', 'shared.js'), 'utf8'), context);
const { normalizeServerUrl, settings, defaults } = context.Trn;

test('normalizes supported loopback HTTP origins and preserves settings defaults', () => {
  assert.equal(normalizeServerUrl('http://127.0.0.1:47831'), 'http://127.0.0.1:47831');
  assert.equal(normalizeServerUrl('http://localhost:8080/'), 'http://localhost:8080');
  assert.equal(normalizeServerUrl('http://[::1]:65535'), 'http://[::1]:65535');
  assert.equal(normalizeServerUrl('http://LOCALHOST'), 'http://localhost');
  assert.deepEqual(JSON.parse(JSON.stringify(settings({}))), JSON.parse(JSON.stringify(defaults)));
  assert.equal(settings({ shortcut: 'Alt+Shift+T' }).shortcut, 'Alt+Shift+T');
});

test('rejects non-loopback, non-HTTP, credentials, paths, queries, and invalid ports', () => {
  for (const value of ['', 'https://localhost:47831', 'http://example.com', 'http://localhost.evil',
    'http://user@localhost:47831', 'http://localhost:47831/api', 'http://localhost:47831?x=1',
    'http://localhost:47831#fragment', 'http://localhost:47831/.', 'http://localhost:0',
    'http://localhost:65536', 'ftp://127.0.0.1']) assert.equal(normalizeServerUrl(value), null, value);
});
