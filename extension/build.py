#!/usr/bin/env python3
"""Stage unpacked browser extensions with the appropriate MV3 manifest."""

import argparse
import json
import shutil
from pathlib import Path

HERE = Path(__file__).resolve().parent
FILES = ('shared.js', 'background.js', 'snapshot.js', 'content.js',
         'popup.html', 'popup.js', 'popup.css')


def manifest(browser):
    result = {
        'manifest_version': 3,
        'name': 'trn Local Translate',
        'description': 'Translate visible page text with the local trn HTTP service.',
        'version': (HERE.parent / 'VERSION').read_text().strip(),
        'permissions': ['activeTab', 'scripting', 'storage'],
        'host_permissions': ['http://127.0.0.1/*', 'http://localhost/*', 'http://[::1]/*'],
        'action': {'default_popup': 'popup.html', 'default_title': 'trn Local Translate'},
    }
    if browser == 'firefox':
        result['background'] = {'scripts': ['shared.js', 'background.js']}
        result['browser_specific_settings'] = {'gecko': {
            'id': '{71be9b71-fe15-492d-a05b-d29a405be20f}',
            'strict_min_version': '140.0',
            'data_collection_permissions': {'required': ['none']},
        }}
    else:
        result['background'] = {'service_worker': 'background.js'}
        result['minimum_chrome_version'] = '123'
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('browser', choices=('chrome', 'edge', 'firefox', 'all'))
    parser.add_argument('--out', type=Path, required=True, help='Parent of the staged browser directories')
    args = parser.parse_args()
    for browser in ('chrome', 'edge', 'firefox') if args.browser == 'all' else (args.browser,):
        destination = args.out / browser
        destination.mkdir(parents=True, exist_ok=True)
        for filename in FILES:
            shutil.copyfile(HERE / filename, destination / filename)
        (destination / 'manifest.json').write_text(json.dumps(manifest(browser), indent=2) + '\n')
        print(destination)


if __name__ == '__main__':
    main()
