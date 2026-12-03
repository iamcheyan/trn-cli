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

const capsBody = { ok: true, protocol: 2, model: 'gemma-4b', languages: ['zh', 'ja', 'en'], maxChars: 700, service: 'http' };
const translate = { op: 'translate', id: 'translation-1', text: 'Original', source: 'auto', target: 'en', title: 'private title', url: 'https://private.test' };
const ok = (body, status = 200) => ({ ok: status >= 200 && status < 300, status, json: async () => body });

function setup(fetchImpl = async (url) => url.endsWith('/capabilities') ? ok(capsBody) : ok({ translation: 'Translated', model: capsBody.model })) {
  const onConnect = event();
  const onMessage = event();
  const requests = [];
  const timers = new Map();
  let timerId = 0;
  const browser = { runtime: { id: 'extension-id', onConnect, onMessage }, storage: { local: {
    get: async (defaults) => ({ ...defaults }),
  } } };
  const context = vm.createContext({ browser, AbortController, URL,
    fetch(url, options) { requests.push({ url, options }); return fetchImpl(url, options, requests); },
    setTimeout(fn, delay) { timers.set(++timerId, { fn, delay }); return timerId; },
    clearTimeout(id) { timers.delete(id); },
  });
  for (const name of ['shared.js', 'background.js']) {
    vm.runInContext(readFileSync(join(__dirname, '..', name), 'utf8'), context, { filename: name });
  }
  return {
    requests, timers,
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

async function tick() { await new Promise((resolve) => setImmediate(resolve)); }

test('fetches capabilities and posts only text and language fields', async () => {
  const { connect, requests } = setup();
  const client = await connect();
  assert.deepEqual(await handshake(client), { id: 'caps', ...capsBody, maxChars: 700 });
  assert.equal(requests[0].url, 'http://127.0.0.1:47831/capabilities');
  await client.onMessage.emit(translate);
  await tick();
  const request = requests[1];
  assert.equal(request.url, 'http://127.0.0.1:47831/translate');
  assert.equal(request.options.method, 'POST');
  assert.deepEqual(JSON.parse(request.options.body), { text: 'Original', source_lang: 'auto', target_lang: 'en' });
  assert.deepEqual(client.sent.at(-1), { id: translate.id, ok: true, text: 'Translated', model: 'gemma-4b' });
});

test('passes server error messages through', async () => {
  const { connect } = setup(async (url) => url.endsWith('/capabilities') ? ok(capsBody) : ok({ error: 'Unsupported language pair' }, 422));
  const client = await connect();
  await handshake(client);
  await client.onMessage.emit(translate);
  await tick();
  assert.deepEqual(client.sent.at(-1), { id: translate.id, ok: false, error: 'Unsupported language pair' });
});

test('network failures explain how to start the server and check its address', async () => {
  const { connect } = setup(async () => { throw new TypeError('connection refused'); });
  const client = await connect();
  const result = await handshake(client);
  assert.match(result.error, /trn start/);
  assert.match(result.error, /http:\/\/127\.0\.0\.1:47831/);
});

test('cancel aborts the request and immediately releases its tab slot', async () => {
  let signal;
  const { connect, requests } = setup(async (url, options) => {
    if (url.endsWith('/capabilities')) return ok(capsBody);
    signal = options.signal;
    return new Promise((resolve, reject) => options.signal.addEventListener('abort', () => reject(new Error('aborted'))));
  });
  const first = await connect(7);
  await handshake(first);
  void first.onMessage.emit(translate);
  await tick();
  assert.equal(requests.length, 2);
  await first.onMessage.emit({ id: translate.id, op: 'cancel' });
  await tick();
  assert.equal(signal.aborted, true);
  assert.match(first.sent.at(-1).error, /canceled/i);
  const second = await connect(7);
  await handshake(second);
  void second.onMessage.emit({ ...translate, id: 'retry' });
  await tick();
  assert.equal(requests.filter((request) => request.url.endsWith('/translate')).length, 2);
  await second.onMessage.emit({ id: 'retry', op: 'cancel' });
});

test('rejects invalid protocol and model responses', async () => {
  const badProtocol = setup(async () => ok({ ...capsBody, protocol: 1 }));
  assert.match((await handshake(await badProtocol.connect())).error, /incompatible/);
  const badModel = setup(async (url) => url.endsWith('/capabilities') ? ok(capsBody) : ok({ translation: 'text', model: 'other' }));
  const client = await badModel.connect();
  await handshake(client);
  await client.onMessage.emit(translate);
  await tick();
  assert.match(client.sent.at(-1).error, /invalid translation response/);
});

test('rejects oversized text before making a translation request', async () => {
  const { connect, requests } = setup(async (url) => url.endsWith('/capabilities') ? ok({ ...capsBody, maxChars: 2 }) : ok({ translation: 'x', model: 'gemma-4b' }));
  const client = await connect();
  await handshake(client);
  await client.onMessage.emit({ ...translate, text: '𠀀語文' });
  assert.match(client.sent.at(-1).error, /Invalid translation request/);
  assert.equal(requests.filter((request) => request.url.endsWith('/translate')).length, 0);
});
