// Linux paragraph-inline smoke test. Uses a synthetic local HTTP translation fixture.
// Run under Xvfb; the browser profile and extracted developer package are temporary.
// Usage: node chromium-e2e.mjs chrome|edge /path/to/browser
// Optional: TRN_E2E_PACKAGE=/path/to/extension.zip
//           TRN_E2E_SCREENSHOT=/path/to/result.png
import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import { once } from 'node:events';
import { closeSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { setTimeout as sleep } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';

const [variant, executable] = process.argv.slice(2);
assert.ok(['chrome', 'edge'].includes(variant) && executable,
  'Usage: chromium-e2e.mjs chrome|edge /path/to/browser');
const packagePath = process.env.TRN_E2E_PACKAGE;
const screenshot = process.env.TRN_E2E_SCREENSHOT;
const repo = fileURLToPath(new URL('../../', import.meta.url));
const dir = mkdtempSync(join(tmpdir(), 'trn-selection-e2e-'));
const server = createServer(async (req, res) => {
  const origin = req.headers.origin ?? '*';
  res.setHeader('Access-Control-Allow-Origin', origin);
  res.setHeader('Access-Control-Allow-Methods', 'GET, POST, OPTIONS');
  res.setHeader('Access-Control-Allow-Headers', 'Content-Type');
  res.setHeader('Vary', 'Origin');
  if (req.method === 'OPTIONS') { res.writeHead(204).end(); return; }
  if (req.url === '/capabilities') {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ ok: true, protocol: 2, model: 'fixture-model', languages: ['zh', 'ja', 'en'], maxChars: 700 }));
    return;
  }
  if (req.url === '/translate' && req.method === 'POST') {
    let body = '';
    for await (const chunk of req) body += chunk;
    const input = JSON.parse(body).text;
    await sleep(700);
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ translation: input === 'Good morning.' ? '早上好。' : '很高兴见到你。', model: 'fixture-model' }));
    return;
  }
  res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
  res.end('<!doctype html><meta charset="utf-8"><main><p id="source" lang="en">Good morning.</p><p id="second" lang="en">Nice to meet you.</p><p id="private">Never selected sentinel.</p></main>');
});
let browser;
const sockets = [];

async function until(description, check, ms = 10000) {
  const deadline = Date.now() + ms;
  do {
    const result = await check();
    if (result) return result;
    await sleep(100);
  } while (Date.now() < deadline);
  throw new Error(`Timed out waiting for ${description}`);
}

async function attach(target) {
  const ws = new WebSocket(target.webSocketDebuggerUrl);
  sockets.push(ws);
  const pending = new Map();
  let id = 0;
  ws.addEventListener('message', ({ data }) => {
    const message = JSON.parse(data);
    if (message.method === 'Runtime.exceptionThrown') console.error('CDP exception:', message.params.exceptionDetails?.text);
    if (message.method === 'Runtime.consoleAPICalled') console.error('Extension console:', message.params.args?.map((arg) => arg.value ?? arg.description).join(' '));
    if (!message.id) return;
    pending.get(message.id)?.(message);
    pending.delete(message.id);
  });
  await once(ws, 'open');
  return async (method, params = {}, sessionId) => {
    const message = await new Promise((receive) => {
      pending.set(++id, receive);
      ws.send(JSON.stringify({ id, method, params, sessionId }));
    });
    assert.ok(!message.error, JSON.stringify(message.error));
    return message.result;
  };
}

async function evaluate(cdp, expression) {
  const result = await cdp('Runtime.evaluate', { expression, awaitPromise: true, returnByValue: true });
  assert.ok(!result.exceptionDetails, JSON.stringify(result.exceptionDetails));
  return result.result.value;
}

try {
  let staged;
  if (packagePath) {
    execFileSync('unzip', ['-q', resolve(packagePath), '-d', dir]);
    staged = join(dir, 'extension');
  } else {
    staged = join(dir, variant);
    execFileSync('python3', [join(repo, 'extension/build.py'), variant, '--out', dir]);
  }
  const manifest = JSON.parse(readFileSync(join(staged, 'manifest.json'), 'utf8'));
  assert.deepEqual(manifest.permissions, ['activeTab', 'scripting', 'storage', 'contextMenus']);
  assert.ok(manifest.commands?.['translate-selection']);
  assert.ok(!manifest.content_scripts && !manifest.host_permissions?.includes('<all_urls>'));

  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  const fixtureUrl = `http://127.0.0.1:${server.address().port}`;
  if (packagePath) {
    const sharedPath = join(staged, 'shared.js');
    const shared = readFileSync(sharedPath, 'utf8');
    const updated = shared.replace("serverUrl: 'http://127.0.0.1:47831'", `serverUrl: '${fixtureUrl}'`);
    assert.notEqual(updated, shared, 'Could not configure fixture API URL in packaged extension.');
    writeFileSync(sharedPath, updated);
  }
  const pageUrl = `${fixtureUrl}/`;
  const profile = join(dir, 'profile');
  const log = openSync(join(dir, 'browser.log'), 'w');
  browser = spawn(resolve(executable), ['--no-sandbox', '--disable-dev-shm-usage', '--disable-background-networking',
    '--no-first-run', '--no-default-browser-check', '--disable-gpu', '--remote-debugging-port=0', '--ozone-platform=x11',
    '--enable-unsafe-extension-debugging', `--user-data-dir=${profile}`,
    ...(variant === 'edge' ? ['--window-position=0,0', '--window-size=1200,720', '--force-device-scale-factor=1'] : []),
    `--disable-extensions-except=${staged}`, `--load-extension=${staged}`, pageUrl], {
    env: { ...process.env, HOME: dir, XDG_CONFIG_HOME: join(dir, '.config'),
      XDG_CACHE_HOME: join(dir, '.cache'), XDG_DATA_HOME: join(dir, '.data'),
      XDG_STATE_HOME: join(dir, '.state'), DBUS_SESSION_BUS_ADDRESS: `unix:path=${join(dir, 'no-bus')}` },
    stdio: ['ignore', 'ignore', log],
  });
  closeSync(log);

  const portFile = join(profile, 'DevToolsActivePort');
  const port = await until('CDP port', () => existsSync(portFile) && readFileSync(portFile, 'utf8').split('\n')[0], 25000);
  const targets = async () => (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
  const workerTarget = await until('extension worker', async () => (await targets()).find((target) => target.type === 'service_worker' && target.url.startsWith('chrome-extension://')));
  const worker = await attach(workerTarget);
  await worker('Runtime.enable');
  const page = await attach(await until('synthetic page', async () => (await targets()).find((target) => target.url === pageUrl)));
  const browserVersion = await (await fetch(`http://127.0.0.1:${port}/json/version`)).json();
  await page('Page.bringToFront');
  await until('fixture visible', () => evaluate(page, '!document.hidden'));
  await evaluate(page, `(() => { const node=document.querySelector('#source').firstChild; const range=document.createRange(); range.selectNodeContents(node); const selection=getSelection(); selection.removeAllRanges(); selection.addRange(range); })()`);
  assert.equal(await evaluate(page, 'getSelection().toString()'), 'Good morning.');
  const firstPoint = await evaluate(page, `(() => { const r=document.querySelector('#source').getBoundingClientRect(); return [screenX+r.left+10,screenY+(outerHeight-innerHeight)+r.top+10]; })()`);
  const visibleWindows = execFileSync('xdotool', ['search', '--onlyvisible', '--pid', String(browser.pid)], { encoding: 'utf8' }).trim().split('\n');
  for (const windowId of visibleWindows) execFileSync('xdotool', ['windowfocus', '--sync', windowId]);
  execFileSync('xdotool', ['mousemove', String(Math.round(firstPoint[0])), String(Math.round(firstPoint[1])), 'click', '3']);
  await sleep(700);
  execFileSync('xdotool', ['mousemove', String(Math.round(firstPoint[0] + 130)), String(Math.round(firstPoint[1] + 270)), 'click', '1']);
  await until('circular paragraph progress indicator', async () => evaluate(page,
    `!!document.querySelector('[data-trn-translation-control]')?.shadowRoot?.querySelector('.spinner')`));
  console.log('circular paragraph progress indicator appeared');
  const result = await until('inline paragraph translation', async () => evaluate(page,
    `(() => { const panel=document.querySelector('[data-trn-translation-text]'); return panel?.dataset.ready === 'true' ? panel.textContent : ''; })()`), 25000);
  console.log('First paragraph translated:', result);
  assert.match(result, /早上好。/);
  const first = await evaluate(page, `(() => { const panel=document.querySelector('[data-trn-translation-text]'); const button=document.querySelector('[data-trn-translation-control]')?.shadowRoot?.querySelector('button'); return {text:panel?.textContent, hidden:panel?.hidden, adjacent:panel?.previousElementSibling?.id, expanded:button?.getAttribute('aria-expanded')}; })()`);
  assert.deepEqual(first, { text: result, hidden: false, adjacent: 'source', expanded: 'true' });
  await evaluate(page, `document.querySelector('[data-trn-translation-control]')?.shadowRoot?.querySelector('button')?.click()`);
  assert.equal(await evaluate(page, `document.querySelector('[data-trn-translation-text]')?.hidden`), true);
  await evaluate(page, `document.querySelector('[data-trn-translation-control]')?.shadowRoot?.querySelector('button')?.click()`);
  assert.equal(await evaluate(page, `document.querySelector('[data-trn-translation-text]')?.hidden`), false);

  await evaluate(page, `(() => { const node=document.querySelector('#second').firstChild; const range=document.createRange(); range.selectNodeContents(node); const selection=getSelection(); selection.removeAllRanges(); selection.addRange(range); })()`);
  const secondPoint = await evaluate(page, `(() => { const r=document.querySelector('#second').getBoundingClientRect(); return [screenX+r.left+10,screenY+(outerHeight-innerHeight)+r.top+10]; })()`);
  for (const windowId of visibleWindows) execFileSync('xdotool', ['windowfocus', '--sync', windowId]);
  execFileSync('xdotool', ['mousemove', String(Math.round(secondPoint[0])), String(Math.round(secondPoint[1])), 'click', '3']);
  await sleep(700);
  execFileSync('xdotool', ['mousemove', String(Math.round(secondPoint[0] + 130)), String(Math.round(secondPoint[1] + 270)), 'click', '1']);
  console.log('Second context menu selected');
  const second = await until('second inline paragraph translation', async () => evaluate(page,
    `(() => { const panels=[...document.querySelectorAll('[data-trn-translation-text]')]; const panel=panels.find(x=>x.previousElementSibling?.id==='second'); return panel?.dataset.ready==='true' ? panel.textContent : ''; })()`), 90000);
  const persistent = await evaluate(page, `(() => { const panels=[...document.querySelectorAll('[data-trn-translation-text]')]; const controls=[...document.querySelectorAll('[data-trn-translation-control]')]; const secondPanel=panels.find(x=>x.previousElementSibling?.id==='second'); const secondControl=controls.find(x=>x.dataset.trnTranslationControl===secondPanel?.dataset.trnTranslationText); return {count:panels.length, first:panels.find(x=>x.previousElementSibling?.id==='source')?.textContent, second:secondPanel?.textContent, secondHidden:secondPanel?.hidden, secondButton:secondControl?.shadowRoot?.querySelector('button')?.textContent}; })()`);
  assert.equal(persistent.count, 2);
  assert.match(persistent.first, /早上好。/);
  assert.equal(persistent.second, second);
  assert.equal(persistent.secondHidden, false);
  assert.equal(persistent.secondButton, '▾');
  assert.doesNotMatch(second, /Never selected sentinel/);
  console.log(`${browserVersion.Browser} translated two paragraphs inline and kept both results: ${JSON.stringify(persistent)}`);
  if (screenshot) {
    const capture = await page('Page.captureScreenshot', { format: 'png', captureBeyondViewport: false });
    writeFileSync(screenshot, Buffer.from(capture.data, 'base64'));
  }
} catch (error) {
  const log = join(dir, 'browser.log');
  if (existsSync(log)) console.error(readFileSync(log, 'utf8').split('\n').slice(-12).join('\n'));
  console.error(error);
  process.exitCode = 1;
} finally {
  for (const socket of sockets) socket.close();
  if (browser?.exitCode === null) {
    const exited = once(browser, 'exit');
    browser.kill();
    await exited;
  }
  server.close();
  await sleep(300);
  rmSync(dir, { recursive: true, force: true, maxRetries: 5 });
}
