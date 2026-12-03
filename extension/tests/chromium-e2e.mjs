// Linux only. Run inside xvfb-run with Node 22+ and xdotool.
// Edge uses X11 toolbar coordinates. Use a 1280x800 or larger virtual screen.
// Usage: node extension/tests/chromium-e2e.mjs chrome|edge /path/to/browser /path/to/trn
// Optional: TRN_E2E_CONFIG=/path/to/config.json (copied into the temporary XDG config),
// TRN_E2E_EXPECT_MODEL=canonical-model-id, TRN_E2E_SCREENSHOT=/path/to/result.png.
// Native host settings such as TRN_MODEL_PATH, TRN_PYTHON, and TRN_PORT are inherited.
import assert from 'node:assert/strict';
import { execFileSync, spawn } from 'node:child_process';
import { createHash } from 'node:crypto';
import { once } from 'node:events';
import { closeSync, copyFileSync, existsSync, mkdirSync, mkdtempSync, openSync, readFileSync, rmSync, writeFileSync } from 'node:fs';
import { createServer } from 'node:http';
import { tmpdir } from 'node:os';
import { join, resolve } from 'node:path';
import { setTimeout as sleep } from 'node:timers/promises';
import { fileURLToPath } from 'node:url';

const [variant, executable, bridge] = process.argv.slice(2);
assert.ok(['chrome', 'edge'].includes(variant) && executable && bridge,
  'Usage: chromium-e2e.mjs chrome|edge /path/to/browser /path/to/trn');
const { TRN_E2E_CONFIG: selection, TRN_E2E_EXPECT_MODEL: expectedModel,
  TRN_E2E_SCREENSHOT: screenshot } = process.env;
const repo = fileURLToPath(new URL('../../', import.meta.url));
const dir = mkdtempSync(join(tmpdir(), 'trn-browser-test-'));
const server = createServer((_, res) => {
  res.setHeader('Content-Type', 'text/html; charset=utf-8');
  res.end('<!doctype html><p style="font:20px serif">Good morning.</p><form><p>Excluded form text.</p></form>');
});
let browser;
const sockets = [];

async function until(description, check, ms = 8000) {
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

async function click(cdp, x, y) {
  for (const type of ['mousePressed', 'mouseReleased']) {
    await cdp('Input.dispatchMouseEvent', { type, x, y, button: 'left', clickCount: 1 });
  }
}

function* descend(node) {
  if (!node) return;
  yield node;
  for (const child of [...(node.children ?? []), ...(node.shadowRoots ?? [])]) yield* descend(child);
}

try {
  const staged = join(dir, variant);
  execFileSync('python3', [join(repo, 'extension/build.py'), variant, '--out', dir]);
  const manifestPath = join(staged, 'manifest.json');
  const manifest = JSON.parse(readFileSync(manifestPath, 'utf8'));
  assert.deepEqual(manifest.permissions, ['activeTab', 'scripting', 'storage', 'nativeMessaging']);
  assert.ok(!manifest.host_permissions && !manifest.optional_host_permissions && !manifest.content_scripts);
  if (variant === 'chrome') {
    // This test-only shortcut invokes the real toolbar action and grants activeTab.
    manifest.commands = { _execute_action: { suggested_key: { default: 'Ctrl+Shift+Y' } } };
    writeFileSync(manifestPath, JSON.stringify(manifest));
  }

  server.listen(0, '127.0.0.1');
  await once(server, 'listening');
  const pageUrl = `http://127.0.0.1:${server.address().port}/`;
  const profile = join(dir, 'profile');
  const config = join(dir, '.config');
  if (selection) {
    mkdirSync(join(config, 'trn'), { recursive: true });
    copyFileSync(selection, join(config, 'trn', 'config.json'));
  }
  const log = openSync(join(dir, 'browser.log'), 'w');
  browser = spawn(resolve(executable), ['--no-sandbox', '--disable-dev-shm-usage', '--disable-background-networking',
    '--no-first-run', '--no-default-browser-check', '--disable-gpu', '--remote-debugging-port=0', '--ozone-platform=x11',
    '--enable-unsafe-extension-debugging', `--user-data-dir=${profile}`,
    ...(variant === 'edge' ? ['--window-position=0,0', '--window-size=1200,720', '--force-device-scale-factor=1'] : []),
    `--disable-extensions-except=${staged}`, `--load-extension=${staged}`, pageUrl], {
    env: { ...process.env, HOME: dir, XDG_CONFIG_HOME: config, XDG_CACHE_HOME: join(dir, '.cache'),
      XDG_DATA_HOME: join(dir, '.data'), XDG_STATE_HOME: join(dir, '.state'),
      DBUS_SESSION_BUS_ADDRESS: `unix:path=${join(dir, 'no-bus')}` },
    stdio: ['ignore', 'ignore', log],
  });
  closeSync(log);

  const portFile = join(profile, 'DevToolsActivePort');
  const port = await until('the CDP port', () => existsSync(portFile) && readFileSync(portFile, 'utf8').split('\n')[0], 25000);
  const targets = async () => (await fetch(`http://127.0.0.1:${port}/json/list`)).json();
  const extensionId = createHash('sha256').update(staged).digest('hex').slice(0, 32)
    .replace(/[0-9a-f]/g, (digit) => String.fromCharCode(97 + Number.parseInt(digit, 16)));
  await until('the extension worker', async () => (await targets()).find((target) =>
    target.type === 'service_worker' && target.url === `chrome-extension://${extensionId}/background.js`));
  const registration = execFileSync('python3', [join(repo, 'scripts/install-browser-host.py'), '--browser', variant,
    '--extension-id', extensionId, '--binary', resolve(bridge), '--root', dir], { encoding: 'utf8' }).trim();
  if (variant === 'chrome') {
    for (const brand of ['chromium', 'google-chrome-for-testing']) {
      const nativeDir = join(config, brand, 'NativeMessagingHosts');
      mkdirSync(nativeDir, { recursive: true });
      copyFileSync(registration, join(nativeDir, 'com.trn.bridge.json'));
    }
  }
  // Some Chromium builds look relative to the custom user-data-dir.
  mkdirSync(join(profile, 'NativeMessagingHosts'), { recursive: true });
  copyFileSync(registration, join(profile, 'NativeMessagingHosts', 'com.trn.bridge.json'));

  const page = await attach(await until('the test page', async () => (await targets()).find((target) => target.url === pageUrl)));
  const popupUrl = `chrome-extension://${extensionId}/popup.html`;
  const browserTarget = await (await fetch(`http://127.0.0.1:${port}/json/version`)).json();
  const browserCdp = await attach(browserTarget);
  await page('Page.bringToFront');
  assert.equal(await evaluate(page, `!!document.querySelector('trn-local-translation')`), false);
  if (variant === 'edge') {
    // Open the Edge 142 toolbar's Extensions menu and click its sole extension row.
    execFileSync('xdotool', ['mousemove', '951', '54', 'click', '1']);
    await sleep(300);
    execFileSync('xdotool', ['mousemove', '745', '128', 'click', '1']);
  }
  const popupTarget = await until('the popup', async () => {
    const { targetInfos } = await browserCdp('Target.getTargets', { filter: [{}] });
    const target = targetInfos.find((item) => item.url === popupUrl);
    if (target || variant === 'edge') return target;
    const windowIds = execFileSync('xdotool', ['search', '--onlyvisible', '--pid', String(browser.pid)], { encoding: 'utf8' });
    for (const windowId of windowIds.trim().split('\n')) {
      execFileSync('xdotool', ['windowfocus', windowId, 'key', '--clearmodifiers', 'Control_L+Shift_L+y']);
      await sleep(300);
      const { targetInfos: updated } = await browserCdp('Target.getTargets', { filter: [{}] });
      const popup = updated.find((item) => item.url === popupUrl);
      if (popup) return popup;
    }
  });
  const { sessionId } = await browserCdp('Target.attachToTarget', { targetId: popupTarget.targetId, flatten: true });
  const popup = (method, params) => browserCdp(method, params, sessionId);
  try {
    await until('the enable control', async () => {
      const status = await evaluate(popup, `document.querySelector('#status')?.textContent`);
      assert.ok(!status?.startsWith('Could not'), status);
      return evaluate(popup, `document.querySelector('#toggle')?.disabled === false`);
    });
  } catch (error) {
    console.error(await evaluate(popup, `({ url: location.href, heading: document.querySelector('h1')?.textContent,
      status: document.querySelector('#status, #error-code, .error-code')?.textContent })`));
    throw error;
  }
  await evaluate(popup, `document.querySelector('#toggle').click()`);
  await until('content script injection', async () => {
    const status = await evaluate(popup, `document.querySelector('#status').textContent`);
    assert.ok(!status.includes('does not allow') && !status.includes('Could not'), status);
    return evaluate(page, `!!document.querySelector('trn-local-translation')`);
  });
  execFileSync('xdotool', ['key', 'Escape']);
  await until('the toolbar popup to close', async () => {
    const { targetInfos } = await browserCdp('Target.getTargets', { filter: [{}] });
    return !targetInfos.some((target) => target.targetId === popupTarget.targetId);
  });
  await page('Page.bringToFront');
  await until('the visible fixture tab', () => evaluate(page, '!document.hidden'));

  const dom = async () => [...descend((await page('DOM.getDocument', { depth: -1, pierce: true })).root)];
  const controls = async () => (await dom()).filter((node) => node.nodeName === 'BUTTON');
  async function clickNode(node) {
    const { model } = await page('DOM.getBoxModel', { backendNodeId: node.backendNodeId });
    const [left, top, , , right, bottom] = model.border;
    await click(page, (left + right) / 2, (top + bottom) / 2);
  }
  const start = (await controls()).find((node) => node.attributes?.includes('Translate visible text with trn'));
  assert.ok(start, 'Expected the page edge control');
  console.log(`${variant} toolbar popup enabled the fixture through activeTab`);
  const notice = (nodes) => {
    const status = nodes.find((node) => node.attributes?.includes('notice'));
    return [...descend(status)].filter((node) => node.nodeType === 3).map((node) => node.nodeValue).join('');
  };
  await clickNode(start);
  const ready = await until('a translation from the real native host', async () => {
    const nodes = await dom();
    const status = notice(nodes);
    assert.ok(!status || status.startsWith('Connecting to') || status.startsWith('Local model:'), status);
    const buttons = nodes.filter((node) => node.nodeName === 'BUTTON');
    const failed = buttons.find((node) => node.attributes?.some((attr) => attr.startsWith('Translation failed')));
    if (failed) {
      await clickNode(failed);
      const output = (await dom()).find((node) => node.attributes?.includes('translation'));
      assert.fail([...descend(output)].filter((node) => node.nodeType === 3).map((node) => node.nodeValue).join('') || 'Translation failed');
    }
    return buttons.find((node) => node.attributes?.some((attr) => attr.startsWith('Translation ready')));
  }, 105000);
  assert.equal((await controls()).length, 3, 'The form text must not produce a translation control');
  await clickNode(ready);
  const nodes = await dom();
  const translation = nodes.find((node) => node.attributes?.includes('translation'));
  const text = [...descend(translation)].filter((node) => node.nodeType === 3).map((node) => node.nodeValue).join('');
  assert.match(text, /[\u3400-\u9fff]/);
  const modelNotice = notice(nodes);
  if (expectedModel) assert.equal(modelNotice, `Local model: ${expectedModel}`, 'Unexpected page model notice');
  console.log(`${browserTarget.Browser} translated through the native bridge: ${text}`);
  if (modelNotice) console.log(modelNotice);
  if (screenshot) {
    const { data } = await page('Page.captureScreenshot', { format: 'png', captureBeyondViewport: false });
    writeFileSync(screenshot, Buffer.from(data, 'base64'));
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
  await sleep(400);
  rmSync(dir, { recursive: true, force: true, maxRetries: 5 });
}
