#!/usr/bin/env python3
"""Explicit per-user native host registration. --root supports isolated testing."""
import argparse
import json
import os
from pathlib import Path
import re
import shutil
import sys

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('--browser', choices=['chrome', 'edge', 'firefox'], required=True)
parser.add_argument('--extension-id', required=True)
parser.add_argument('--binary', type=Path, required=True, help='trn binary built with browser-host support')
parser.add_argument('--root', type=Path, default=Path.home(), help='user home or isolated test home')
parser.add_argument('--uninstall', action='store_true')
args = parser.parse_args()
if args.browser != 'firefox' and not re.fullmatch('[a-p]{32}', args.extension_id):
    parser.error('Chromium extension ID must contain 32 letters a-p')
if args.browser == 'firefox' and not re.fullmatch(r'[A-Za-z0-9@._{}-]{1,128}', args.extension_id):
    parser.error('invalid Firefox extension ID')
if sys.platform == 'darwin':
    locations = {'chrome': 'Library/Application Support/Google/Chrome/NativeMessagingHosts',
                 'edge': 'Library/Application Support/Microsoft Edge/NativeMessagingHosts',
                 'firefox': 'Library/Application Support/Mozilla/NativeMessagingHosts'}
elif sys.platform == 'win32':
    locations = {name: 'AppData/Local/trn/native-manifests/' + name for name in ['chrome', 'edge', 'firefox']}
else:
    config = Path(os.environ.get('XDG_CONFIG_HOME', str(args.root / '.config'))) if args.root == Path.home() else args.root / '.config'
    locations = {'chrome': str(config / 'google-chrome/NativeMessagingHosts'),
                 'edge': str(config / 'microsoft-edge/NativeMessagingHosts'),
                 'firefox': str(args.root / '.mozilla/native-messaging-hosts')}
manifest_path = args.root / locations[args.browser] / 'com.trn.bridge.json'
install_dir = args.root / '.local/share/trn/browser-host' / args.browser
host_path = install_dir / ('trn-browser-host.exe' if sys.platform == 'win32' else 'trn-browser-host')
registry_key = {'chrome': r'Software\Google\Chrome\NativeMessagingHosts\com.trn.bridge',
                'edge': r'Software\Microsoft\Edge\NativeMessagingHosts\com.trn.bridge',
                'firefox': r'Software\Mozilla\NativeMessagingHosts\com.trn.bridge'}[args.browser]
if args.uninstall:
    manifest_path.unlink(missing_ok=True)
    host_path.unlink(missing_ok=True)
    if sys.platform == 'win32':
        import winreg
        try:
            winreg.DeleteKey(winreg.HKEY_CURRENT_USER, registry_key)
        except FileNotFoundError:
            pass
    print('Removed trn native host registration for ' + args.browser)
    raise SystemExit()
if not args.binary.is_file():
    parser.error('binary does not exist')
install_dir.mkdir(parents=True, exist_ok=True)
# Native hosts receive no CLI subcommand. The executable name selects bridge mode.
if args.binary.resolve() != host_path.resolve():
    shutil.copy2(args.binary.resolve(), host_path)
host_path.chmod(0o700)
manifest = {'name': 'com.trn.bridge', 'description': 'trn local translation bridge',
            'path': str(host_path.resolve()), 'type': 'stdio'}
if args.browser == 'firefox':
    manifest['allowed_extensions'] = [args.extension_id]
else:
    manifest['allowed_origins'] = ['chrome-extension://' + args.extension_id + '/']
manifest_path.parent.mkdir(parents=True, exist_ok=True)
manifest_path.write_text(json.dumps(manifest, indent=2) + '\n', encoding='utf-8')
manifest_path.chmod(0o600)
if sys.platform == 'win32':
    import winreg
    with winreg.CreateKey(winreg.HKEY_CURRENT_USER, registry_key) as key:
        winreg.SetValueEx(key, '', 0, winreg.REG_SZ, str(manifest_path.resolve()))
print(manifest_path)
