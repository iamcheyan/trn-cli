#!/usr/bin/env python3
"""Firefox paragraph-inline browser smoke test against a synthetic loopback HTTP API."""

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
SOURCE = 'Good morning.'
PORT = 47831


class Fixture(BaseHTTPRequestHandler):
    def cors(self):
        self.send_header('Access-Control-Allow-Origin', self.headers.get('Origin', '*'))
        self.send_header('Access-Control-Allow-Methods', 'GET, POST, OPTIONS')
        self.send_header('Access-Control-Allow-Headers', 'Content-Type')
        self.send_header('Vary', 'Origin')

    def do_OPTIONS(self):
        self.send_response(204)
        self.cors()
        self.end_headers()

    def do_POST(self):
        body = json.loads(self.rfile.read(int(self.headers.get('Content-Length', '0'))))
        time.sleep(.7)
        translation = '早上好。' if body['text'] == SOURCE else '很高兴见到你。'
        data = json.dumps({'translation': translation, 'model': 'fixture-model'}).encode()
        self.send_response(200)
        self.cors()
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        if self.path == '/capabilities':
            data = json.dumps({'ok': True, 'protocol': 2, 'model': 'fixture-model',
                               'languages': ['zh', 'ja', 'en'], 'maxChars': 700}).encode()
            self.send_response(200)
            self.cors()
            self.send_header('Content-Type', 'application/json')
            self.send_header('Content-Length', str(len(data)))
            self.end_headers()
            self.wfile.write(data)
            return
        page = ('<!doctype html><meta charset="utf-8"><title>Selection fixture</title>'
                f'<p id="source" lang="en">{SOURCE}</p>'
                '<p id="second" lang="en">Nice to meet you.</p>'
                '<p id="private">Never selected sentinel.</p>').encode()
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


def wait(check, description, timeout=12):
    end = time.monotonic() + timeout
    while time.monotonic() < end:
        if result := check():
            return result
        time.sleep(.1)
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


def exercise(browser, env, bundle, base, screenshot, browser_pid):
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
    click(wait(lambda: browser.js('const action=' + json.dumps(action_id) + ''';
        const { CustomizableUI } = ChromeUtils.importESModule('resource:///modules/CustomizableUI.sys.mjs');
        CustomizableUI.addWidgetToArea(action, 'nav-bar');
        const el = document.getElementById(action);
        if (el) { const r=el.getBoundingClientRect(); if(r.width>0) return [el.screenX,el.screenY,r.width,r.height]; }
    '''), 'toolbar action did not appear'))
    popup = '''const frame=[...document.querySelectorAll('panel[panelopen=true] browser')]
      .find(el=>el.currentURI?.spec.endsWith('/popup.html'))?.contentDocument;'''
    wait(lambda: browser.js(popup + '''
      return !!frame?.getElementById('testConnection') && !!frame?.getElementById('shortcut');
    '''), 'extension settings popup did not open')
    shortcut = browser.js(popup + '''return frame.getElementById('shortcut').value;''')
    if not shortcut:
        raise RuntimeError('The shortcut setting is empty')
    browser.js(popup + '''frame.getElementById('testConnection').click();''')
    connection = wait(lambda: browser.js(popup + '''
      const text=frame?.getElementById('status')?.textContent;
      return text?.includes('fixture-model') ? text : null;
    '''), 'local HTTP API connection test did not report the expected model', timeout=20)
    print('Popup API connection:', connection, 'shortcut:', shortcut)
    subprocess.run(['xdotool', 'key', 'Escape'], env=env, check=True, timeout=5)
    browser.cmd('Marionette:SetContext', value='content')

    selected = browser.js('''
      const node=document.querySelector('#source').firstChild;
      const range=document.createRange(); range.selectNodeContents(node);
      const selection=getSelection(); selection.removeAllRanges(); selection.addRange(range);
      return selection.toString();
    ''')
    if selected != SOURCE:
        raise RuntimeError(f'Unexpected selected text: {selected!r}')
    windows = subprocess.check_output(['xdotool', 'search', '--onlyvisible', '--pid', str(browser_pid)], env=env, text=True).split()
    for window_id in windows:
        subprocess.run(['xdotool', 'windowfocus', '--sync', window_id], env=env, check=True, timeout=5)
    point = browser.js('''const r=document.querySelector('#source').getBoundingClientRect(); return [window.mozInnerScreenX+r.left+10,window.mozInnerScreenY+r.top+10];''')
    subprocess.run(['xdotool', 'mousemove', str(round(point[0])), str(round(point[1])), 'click', '3'], env=env, check=True, timeout=5)
    time.sleep(.3)
    subprocess.run(['import', '-window', 'root', '/tmp/trn-firefox-menu.png'], env=env, check=True, timeout=10)
    subprocess.run(['xdotool', 'key', 'End', 'Return'], env=env, check=True, timeout=5)
    translated = wait(lambda: browser.js('''
      const panel=document.querySelector('[data-trn-translation-text]');
      return panel?.dataset.ready === 'true' ? panel.textContent : null;
    '''), 'first inline paragraph translation did not complete', timeout=30)
    if '早上好。' not in translated:
        raise RuntimeError(f'Unexpected paragraph translation: {translated!r}')
    initial = browser.js('''
      const panel=document.querySelector('[data-trn-translation-text]');
      const button=document.querySelector('[data-trn-translation-control]')?.shadowRoot?.querySelector('button');
      return {hidden:panel?.hidden, adjacent:panel?.previousElementSibling?.id, expanded:button?.getAttribute('aria-expanded')};
    ''')
    if initial != {'hidden': False, 'adjacent': 'source', 'expanded': 'true'}:
        raise RuntimeError(f'Inline translation was not initially collapsed beneath its paragraph: {initial!r}')
    browser.js('''
      const node=document.querySelector('#second').firstChild;
      const range=document.createRange(); range.selectNodeContents(node);
      const selection=getSelection(); selection.removeAllRanges(); selection.addRange(range);
    ''')
    for window_id in windows:
        subprocess.run(['xdotool', 'windowfocus', '--sync', window_id], env=env, check=True, timeout=5)
    second_point = browser.js('''const r=document.querySelector('#second').getBoundingClientRect(); return [window.mozInnerScreenX+r.left+10,window.mozInnerScreenY+r.top+10];''')
    subprocess.run(['xdotool', 'mousemove', str(round(second_point[0])), str(round(second_point[1])), 'click', '3'], env=env, check=True, timeout=5)
    time.sleep(.3)
    subprocess.run(['xdotool', 'key', 'End', 'Return'], env=env, check=True, timeout=5)
    second = wait(lambda: browser.js('''
      const panel=[...document.querySelectorAll('[data-trn-translation-text]')]
        .find(item=>item.previousElementSibling?.id==='second');
      return panel?.dataset.ready === 'true' ? panel.textContent : null;
    '''), 'second paragraph translation did not complete', timeout=30)
    persistent = browser.js('''
      const panels=[...document.querySelectorAll('[data-trn-translation-text]')];
      const controls=[...document.querySelectorAll('[data-trn-translation-control]')];
      const first=panels.find(item=>item.previousElementSibling?.id==='source');
      const second=panels.find(item=>item.previousElementSibling?.id==='second');
      return {count:panels.length, first:first?.textContent, second:second?.textContent,
        firstStyle:first&&[getComputedStyle(first).display,getComputedStyle(first).color,first.getBoundingClientRect().height,first.innerText],
        secondHidden:second?.hidden,
        secondButton:controls.find(item=>item.dataset.trnTranslationControl===second?.dataset.trnTranslationText)?.shadowRoot?.querySelector('button')?.textContent};
    ''')
    if persistent['count'] != 2 or persistent['first'] != translated or persistent['second'] != second or \
            persistent['secondHidden'] is not False or persistent['secondButton'] != '▾':
        raise RuntimeError(f'Inline translations did not persist and collapse for both paragraphs: {persistent!r}')
    print('PASS Firefox inline translation and persistent multi-paragraph results:', persistent)
    time.sleep(.5)
    browser.js('new Promise(resolve => requestAnimationFrame(() => requestAnimationFrame(resolve)))')
    if screenshot:
        subprocess.run(['import', '-window', 'root', str(screenshot)], env=env, check=True, timeout=10)


def run(zip_path, root, screenshot=None):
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
               MOZ_ENABLE_WAYLAND='0', LANG='C.UTF-8', LC_ALL='C.UTF-8')
    for key in ('WAYLAND_DISPLAY', 'MOZ_HEADLESS', 'SESSION_MANAGER'):
        env.pop(key, None)
    env['DBUS_SESSION_BUS_ADDRESS'] = f'unix:path={runtime / "no-session-bus"}'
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
        shared = bundle / 'extension' / 'shared.js'
        content = shared.read_text(encoding='utf-8')
        content = content.replace("serverUrl: 'http://127.0.0.1:47831'", f"serverUrl: 'http://127.0.0.1:{fixture.server_port}'")
        shared.write_text(content, encoding='utf-8')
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
                with socket.create_connection(('127.0.0.1', port), timeout=20) as conn, conn.makefile('rb') as stream:
                    browser = Marionette(conn, stream)
                    try:
                        exercise(browser, env, bundle, base, screenshot, process.pid)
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
    parser.add_argument('zip', type=Path, help='Firefox Linux developer ZIP containing extension/, trn, and localization catalogs')
    parser.add_argument('--screenshot', type=Path, help='save a screenshot from the isolated Xvfb display')
    args = parser.parse_args()
    if not os.environ.get('DISPLAY') or not os.environ.get('XAUTHORITY'):
        parser.error('run under a private display using xvfb-run -a')
    with tempfile.TemporaryDirectory(prefix='trn-firefox-e2e-') as directory:
        run(args.zip, Path(directory), args.screenshot)


if __name__ == '__main__':
    main()
