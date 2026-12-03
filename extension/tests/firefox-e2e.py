#!/usr/bin/env python3
"""Translate one synthetic page using the Firefox ZIP and an existing local model."""

import argparse
from contextlib import contextmanager, suppress
import hashlib
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json
import os
from pathlib import Path
import re
import socket
import subprocess
import sys
import tempfile
import threading
import time
from zipfile import ZipFile

ADDON_ID = '{71be9b71-fe15-492d-a05b-d29a405be20f}'
PORT = 47831
SOURCE = 'Good morning.'


class Fixture(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path != '/':
            self.send_error(404)
            return
        page = f'<!doctype html><title>Firefox smoke</title><p id="source">{SOURCE}</p>'.encode()
        self.send_response(200)
        self.send_header('Content-Type', 'text/html; charset=utf-8')
        self.send_header('Content-Length', str(len(page)))
        self.end_headers()
        self.wfile.write(page)


class Marionette:
    def __init__(self, conn, stream):
        self.conn = conn
        self.stream = stream
        self.sequence = 0
        if self.receive()['marionetteProtocol'] != 3:
            raise RuntimeError('Unsupported Marionette protocol')

    def receive(self):
        size = bytearray()
        while (byte := self.stream.read(1)) != b':':
            if not byte:
                raise EOFError('Marionette disconnected')
            size += byte
        return json.loads(self.stream.read(int(size)))

    def cmd(self, name, **args):
        self.sequence += 1
        body = json.dumps([0, self.sequence, name, args]).encode()
        self.conn.sendall(str(len(body)).encode() + b':' + body)
        _, sequence, error, result = self.receive()
        if sequence != self.sequence or error:
            raise RuntimeError(f'{name}: {error or "unexpected Marionette response"}')
        return result

    def js(self, script):
        return self.cmd('WebDriver:ExecuteScript', script=script, args=[],
                        newSandbox=True, sandbox='system')['value']


def wait(check, description, timeout=10):
    end = time.monotonic() + timeout
    while time.monotonic() < end:
        if result := check():
            return result
        time.sleep(0.15)
    raise TimeoutError(description)


@contextmanager
def managed_process(cmd, env, log):
    with log.open('w') as output:
        process = subprocess.Popen(cmd, env=env, stdout=output, stderr=output)
    try:
        yield process
    finally:
        try:
            process.wait(timeout=3)
        except subprocess.TimeoutExpired:
            process.terminate()
            try:
                process.wait(timeout=5)
            except subprocess.TimeoutExpired:
                process.kill()
                process.wait()


def exercise(browser, env, bundle, base):
    session = browser.cmd('WebDriver:NewSession', capabilities={})
    print('Firefox', session['capabilities']['browserVersion'])
    addon = browser.cmd('Addon:Install', path=str(bundle / 'extension'), temporary=True)['value']
    if addon != ADDON_ID:
        raise RuntimeError(f'Unexpected Firefox add-on ID: {addon!r}')
    print('Temporary add-on', addon)
    browser.cmd('WebDriver:Navigate', url=base)
    browser.cmd('Marionette:SetContext', value='chrome')

    def click(coords):
        x, y, w, h = coords
        subprocess.run(['xdotool', 'mousemove', str(round(x + w / 2)), str(round(y + h / 2)),
                        'sleep', '.15', 'mousedown', '1', 'sleep', '.1', 'mouseup', '1'],
                       env=env, check=True, timeout=5)

    action_id = re.sub(r'[^a-z0-9_-]', '_', ADDON_ID.lower()) + '-browser-action'
    click(wait(lambda: browser.js('const action = ' + json.dumps(action_id) + ';' + '''
        const { CustomizableUI } = ChromeUtils.importESModule(
          'resource:///modules/CustomizableUI.sys.mjs');
        CustomizableUI.addWidgetToArea(action, 'nav-bar');
        const el = document.getElementById(action);
        if (el) {
          const rect = el.getBoundingClientRect();
          if (rect.width > 0) return [el.screenX, el.screenY, rect.width, rect.height];
        }
    '''), 'Toolbar action did not appear'))

    # The real toolbar click grants activeTab. Use the opened popup's own button
    # handler, as in the fixture harness, without changing extension permissions.
    popup = '''
        const popup = [...document.querySelectorAll('panel[panelopen=true] browser')]
          .find(el => el.currentURI?.spec.endsWith('/popup.html'))?.contentDocument;
        const toggle = popup?.getElementById('toggle');
    '''
    settings = wait(lambda: browser.js(popup + '''
        if (toggle && !toggle.disabled && toggle.textContent === 'Enable on this tab') {
          return ['source', 'target', 'mode'].map(id => popup.getElementById(id).value);
        }
    '''), 'Toolbar popup did not initialize')
    if settings != ['auto', 'zh', 'paragraph']:
        raise RuntimeError(f'Unexpected popup settings: {settings!r}')
    browser.js(popup + 'toggle.click();')
    status = wait(lambda: browser.js(popup + '''
        if (toggle && !toggle.disabled) {
          return [toggle.textContent, popup.getElementById('status').textContent];
        }
    '''), 'Popup enable did not finish')
    if status[0] != 'Disable on this tab':
        raise RuntimeError(f'Enable on this tab failed: {status!r}')
    print('Popup enabled the tab', settings, status[1])
    subprocess.run(['xdotool', 'key', 'Escape'], env=env, check=True, timeout=5)
    browser.cmd('Marionette:SetContext', value='content')

    def page(script):
        return browser.js('''
            const root = document.querySelector('html > trn-local-translation')
              ?.openOrClosedShadowRoot;
        ''' + script)

    def control(selector):
        return page(f'''
            const el = root?.querySelector({json.dumps(selector)});
            if (el && !el.hidden) {{
              const b = el.getBoundingClientRect();
              if (b.width > 0) return [mozInnerScreenX + b.x, mozInnerScreenY + b.y,
                                      b.width, b.height];
            }}
        ''')

    source = page('return document.getElementById("source").textContent;')
    if source != SOURCE:
        raise RuntimeError(f'Unexpected fixture text: {source!r}')
    start = wait(lambda: control('.edge button:first-child'), 'Page edge control did not appear')
    print(f'Translating {SOURCE!r} to zh at 127.0.0.1:{PORT}')
    began = time.monotonic()
    click(start)
    try:
        ready = wait(lambda: control('.unit[title^="Translation ready"]'),
                     'No translation became ready', timeout=100)
    except TimeoutError as exc:
        details = page('''
            return {notice: root?.querySelector('.notice')?.textContent,
                    units: [...(root?.querySelectorAll('.unit') ?? [])].map(el => el.title)};
        ''')
        raise RuntimeError(f'{exc}: {details!r}') from exc
    units = page('return root.querySelectorAll(".unit").length;')
    if units != 1:
        raise RuntimeError(f'Expected one translation unit, got {units}')
    click(ready)
    translation = wait(lambda: page('''
        return document.querySelector('#source + trn-local-translation')
          ?.openOrClosedShadowRoot?.querySelector('.translation')?.textContent.trim();
    '''), 'Translated text did not render')
    if not any('\u4e00' <= ch <= '\u9fff' for ch in translation):
        raise RuntimeError(f'Expected Chinese text, got {translation!r}')
    print(f'PASS {SOURCE!r} -> {translation!r} ({time.monotonic() - began:.2f}s)')


def run(zip_path, root):
    bundle = root / 'bundle'
    profile = root / 'profile'
    test_home = root / 'home'
    runtime = root / 'runtime'
    for directory in (profile, test_home, runtime):
        directory.mkdir(mode=0o700)
    with zip_path.open('rb') as artifact:
        print('ZIP SHA-256', hashlib.file_digest(artifact, 'sha256').hexdigest())
        artifact.seek(0)
        with ZipFile(artifact) as archive:
            archive.extractall(bundle)
    env = dict(os.environ, HOME=str(test_home), XDG_CONFIG_HOME=str(test_home / '.config'),
               XDG_CACHE_HOME=str(test_home / '.cache'), XDG_DATA_HOME=str(test_home / '.local/share'),
               XDG_STATE_HOME=str(test_home / '.local/state'), XDG_RUNTIME_DIR=str(runtime),
               MOZ_ENABLE_WAYLAND='0', TRN_PORT=str(PORT), LANG='C.UTF-8', LC_ALL='C.UTF-8')
    # An unset address allows X11 to autolaunch D-Bus and a document portal.
    env['DBUS_SESSION_BUS_ADDRESS'] = f'unix:path={runtime / "no-session-bus"}'
    for key in ('WAYLAND_DISPLAY', 'MOZ_HEADLESS', 'SESSION_MANAGER'):
        env.pop(key, None)

    subprocess.run([sys.executable, str(bundle / 'install-browser-host.py'), '--browser', 'firefox',
                    '--extension-id', ADDON_ID, '--binary', str(bundle / 'trn'),
                    '--root', str(test_home)], env=env, check=True, timeout=10)
    (profile / 'user.js').write_text('''
user_pref("marionette.port", 0);
user_pref("browser.shell.checkDefaultBrowser", false);
user_pref("browser.startup.page", 0);
user_pref("browser.aboutwelcome.enabled", false);
user_pref("browser.newtabpage.enabled", false);
user_pref("datareporting.policy.dataSubmissionEnabled", false);
user_pref("network.captive-portal-service.enabled", false);
user_pref("network.connectivity-service.enabled", false);
user_pref("network.trr.mode", 5);
user_pref("network.proxy.type", 1);
user_pref("network.proxy.http", "127.0.0.1");
user_pref("network.proxy.http_port", 1);
user_pref("network.proxy.ssl", "127.0.0.1");
user_pref("network.proxy.ssl_port", 1);
user_pref("network.proxy.no_proxies_on", "127.0.0.1, localhost");
user_pref("browser.region.network.url", "");
user_pref("extensions.webextensions.remote", false);
''', encoding='utf-8')

    with ThreadingHTTPServer(('127.0.0.1', 0), Fixture) as fixture:
        threading.Thread(target=fixture.serve_forever, daemon=True).start()
        base = f'http://127.0.0.1:{fixture.server_port}/'
        firefox = ['firefox-esr', '--no-remote', '--profile', str(profile), '--marionette',
                   '--remote-allow-system-access', 'about:blank']
        try:
            with managed_process(['xfwm4', '--compositor=off'], env, root / 'xfwm.log'), \
                    managed_process(firefox, env, root / 'firefox.log') as process:
                portfile = profile / 'MarionetteActivePort'

                def active_port():
                    if process.poll() is not None:
                        raise RuntimeError(f'Firefox exited with code {process.returncode}')
                    if portfile.exists():
                        return portfile.read_text().strip()

                port = int(wait(active_port, 'Marionette did not start', timeout=25))
                with socket.create_connection(('127.0.0.1', port), timeout=20) as conn, \
                        conn.makefile('rb') as stream:
                    browser = Marionette(conn, stream)
                    try:
                        exercise(browser, env, bundle, base)
                    finally:
                        with suppress(OSError, EOFError, RuntimeError):
                            browser.cmd('Marionette:Quit', flags=['eForceQuit'])
        except Exception:
            for name in ('xfwm.log', 'firefox.log'):
                log = root / name
                if log.exists():
                    print(f'{name}:\n{log.read_text(errors="replace")}', file=sys.stderr)
            raise
        finally:
            fixture.shutdown()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('zip', type=Path, help='checked Firefox Linux development ZIP')
    args = parser.parse_args()
    if not os.environ.get('DISPLAY') or not os.environ.get('XAUTHORITY'):
        parser.error('run under a private display using xvfb-run -a')
    with tempfile.TemporaryDirectory(prefix='trn-firefox-e2e-') as directory:
        run(args.zip, Path(directory))


if __name__ == '__main__':
    main()
