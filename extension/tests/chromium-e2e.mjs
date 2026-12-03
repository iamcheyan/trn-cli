// Linux selection-only smoke test. Run under Xvfb with a running `trn start`.
// Usage: node chromium-e2e.mjs chrome|edge /path/to/browser
// Optional: TRN_E2E_PACKAGE=/path/to/extension.zip TRN_E2E_EXPECT_MODEL=gemma-4b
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
const expectedModel = process.env.TRN_E2E_EXPECT_MODEL;
const screenshot = process.env.TRN_E2E_SCREENSHOT;
const repo = fileURLToPath(new URL('../../', import.meta.url));
const dir = mkdtempSync(join(tmpdir(), 'trn-selection-e2e-'));
const server = createServer((_, res) => {
  res.writeHead(200, { 'Content-Type': 'text/html; charset=utf-8' });
  res.end('<!doctype html><meta charset="utf-8"><p id="source" lang="en">Good morning.</p><p id="private">Never selected sentinel.</p>');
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
  const pageUrl = `http://127.0.0.1:${server.address().port}/`;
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
  const page = await attach(await until('synthetic page', async () => (await targets()).find((target) => target.url === pageUrl)));
  const browserVersion = await (await fetch(`http://127.0.0.1:${port}/json/version`)).json();
  await page('Page.bringToFront');
  await until('fixture visible', () => evaluate(page, '!document.hidden'));
  await evaluate(page, `(() => { const node=document.querySelector('#source').firstChild; const range=document.createRange(); range.selectNodeContents(node); const selection=getSelection(); selection.removeAllRanges(); selection.addRange(range); })()`);
  assert.equal(await evaluate(page, 'getSelection().toString()'), 'Good morning.');
  const windows = execFileSync('xdotool', ['search', '--onlyvisible', '--pid', String(browser.pid)], { encoding: 'utf8' }).trim().split('\n');
  for (const windowId of windows) execFileSync('xdotool', ['windowfocus', '--sync', windowId]);
  execFileSync('xdotool', ['key', ['Control_L', 'Shift_L', 'y'].join('+')]);

  const result = await until('selected text translation toast', async () => evaluate(page,
    `(() => { const host=document.querySelector('#__trn_selection_toast__'); return host?.shadowRoot?.textContent || ''; })()`), 90000);
  assert.match(result, /早上好。/);
  assert.doesNotMatch(result, /Never selected sentinel/);
  console.log(`${browserVersion.Browser} selection shortcut translated through the local HTTP API: ${result}`);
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
