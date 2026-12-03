const assert = require('node:assert/strict');
const { readFileSync } = require('node:fs');
const { join } = require('node:path');
const test = require('node:test');
const vm = require('node:vm');

function event() {
  const listeners = [];
  return {
    addListener: (fn) => listeners.push(fn),
    emit: async (...args) => Promise.all(listeners.map((fn) => fn(...args))),
  };
}

function port() {
  return {
    onMessage: event(), onDisconnect: event(), sent: [], disconnects: 0,
    postMessage(message) { this.sent.push(structuredClone(message)); },
    disconnect() { this.disconnects++; void this.onDisconnect.emit(); },
  };
}

const capabilities = { ok: true, protocol: 1, model: 'local', languages: ['zh', 'ja', 'en'], maxChars: 700 };
const translation = { op: 'translate', id: 'translate-1', text: 'Original', source: 'auto', target: 'en', model: 'local' };

function setup(reply = capabilities) {
  const onConnect = event();
  const natives = [];
  const timers = new Map();
  let nextTimer = 0;
  const browser = { runtime: {
    onConnect,
    sendNativeMessage(host, message) {
      assert.equal(host, 'com.trn.bridge');
      assert.deepEqual(structuredClone(message), { op: 'capabilities' });
      return Promise.resolve(reply);
    },
    connectNative(host) {
      assert.equal(host, 'com.trn.bridge');
      const native = port();
      natives.push(native);
      return native;
    },
  } };
  const context = vm.createContext({ browser,
    setTimeout(fn, delay) { timers.set(++nextTimer, { fn, delay }); return nextTimer; },
    clearTimeout(id) { timers.delete(id); },
  });
  for (const name of ['shared.js', 'background.js']) {
    vm.runInContext(readFileSync(join(__dirname, '..', name), 'utf8'), context, { filename: name });
  }
  return {
    natives, timers,
    async connect(tab = 1, frameId = 0) {
      const client = Object.assign(port(), { name: 'trn-page', sender: { tab: { id: tab }, frameId } });
      await onConnect.emit(client);
      return client;
    },
  };
}

async function handshake(client) {
  await client.onMessage.emit({ id: 'caps', op: 'capabilities' });
  return client.sent.at(-1);
}

test('only sends negotiated model and translation fields to the bridge', async () => {
  const { connect, natives, timers } = setup();
  const client = await connect();
  await client.onMessage.emit(translation);
  assert.equal(natives.length, 0);
  assert.deepEqual(await handshake(client), { id: 'caps', ...capabilities });
  await client.onMessage.emit({ ...translation, url: 'https://example.test/private' });
  const { id, ...expected } = translation;
  assert.deepEqual(natives[0].sent, [expected]);
  const response = { ok: true, model: 'local', text: '<b>Literal text</b>' };
  await natives[0].onMessage.emit(response);
  assert.deepEqual(client.sent.at(-1), { id, ...response });
  assert.equal(natives[0].disconnects, 1);
  assert.equal(timers.size, 0);
});

test('scopes cancellation to the request and tab, disregarding late replies', async () => {
  const { connect, natives } = setup();
  const a = await connect(1);
  const b = await connect(2);
  const sameTab = await connect(1);
  await Promise.all([handshake(a), handshake(b), handshake(sameTab)]);
  await a.onMessage.emit(translation);
  await b.onMessage.emit(translation);
  await sameTab.onMessage.emit(translation);
  assert.match(sameTab.sent.at(-1).error, /already running/);
  await a.onMessage.emit({ op: 'cancel', id: 'old-request' });
  assert.equal(natives[0].disconnects, 0);
  await a.onMessage.emit({ op: 'cancel', id: translation.id });
  assert.equal(natives[0].disconnects, 1);
  assert.equal(natives[1].disconnects, 0);
  assert.match(a.sent.at(-1).error, /canceled/);
  await natives[0].onMessage.emit({ ok: true, text: 'late', model: 'local' });
  assert.equal(a.sent.length, 2);
  await sameTab.onMessage.emit(translation);
  await sameTab.onDisconnect.emit();
  assert.equal(natives[2].disconnects, 1);
  assert.equal(sameTab.sent.length, 2);
});

test('times out a native translation and releases the tab slot', async () => {
  const { connect, natives, timers } = setup();
  const client = await connect();
  await handshake(client);
  await client.onMessage.emit(translation);
  const [{ fn, delay }] = timers.values();
  assert.equal(delay, 90000);
  fn();
  assert.match(client.sent.at(-1).error, /timed out/);
  assert.equal(natives[0].disconnects, 1);
  await client.onMessage.emit({ ...translation, id: 'retry' });
  assert.equal(natives.length, 2);
});

test('enforces frame, protocol, model, and Unicode length bounds', async () => {
  const invalid = setup({ ...capabilities, protocol: 2 });
  assert.equal((await invalid.connect(1, 1)).disconnects, 1);
  assert.equal((await handshake(await invalid.connect())).ok, false);

  const { connect, natives } = setup({ ...capabilities, maxChars: 2 });
  const client = await connect();
  await handshake(client);
  await client.onMessage.emit({ ...translation, text: '𠀀語文' });
  await client.onMessage.emit({ ...translation, text: '𠀀語', model: 'wrong-model' });
  assert.equal(natives.length, 0);
  await client.onMessage.emit({ ...translation, text: '𠀀語' });
  assert.equal(natives.length, 1);
  await natives[0].onMessage.emit({ ok: true, text: 'text', model: 'wrong-model' });
  assert.match(client.sent.at(-1).error, /Invalid translation response/);
});

test('auto source uses Chinese or Japanese HTML language for Han-only text', () => {
  const context = vm.createContext({});
  vm.runInContext(readFileSync(join(__dirname, '../shared.js'), 'utf8'), context);
  const { sourceForText } = context.Trn;
  assert.equal(sourceForText('auto', '会議資料。', 'JA-JP'), 'ja');
  assert.equal(sourceForText('auto', '會議資料', 'zh-Hant'), 'zh');
  assert.equal(sourceForText('auto', '会議資料', ''), 'auto');
  assert.equal(sourceForText('auto', '会議資料', 'en'), 'auto');
  assert.equal(sourceForText('auto', '今日は会議です。', 'zh'), 'auto');
  assert.equal(sourceForText('auto', 'Hello 世界', 'ja'), 'auto');
  assert.equal(sourceForText('en', '会議資料', 'ja'), 'en');
});
