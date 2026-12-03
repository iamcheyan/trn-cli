#!/usr/bin/env python3
"""Build browser-extension ZIPs with the matching trn binary (HTTP API mode)."""
import argparse
import hashlib
import os
from pathlib import Path
import subprocess
import sys
import tempfile
from zipfile import ZIP_DEFLATED, ZipFile, ZipInfo

REPO = Path(__file__).resolve().parents[1]


def add_file(archive, source, name, executable=False):
    # Stable timestamps and modes keep repeated builds comparable.
    entry = ZipInfo(name, date_time=(1980, 1, 1, 0, 0, 0))
    entry.create_system = 3
    entry.external_attr = (0o100755 if executable else 0o100644) << 16
    archive.writestr(entry, source.read_bytes(), compress_type=ZIP_DEFLATED)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--out', type=Path, required=True)
    parser.add_argument('--go', default='go')
    parser.add_argument('--goos', choices=['linux', 'darwin', 'windows'], required=True)
    parser.add_argument('--goarch', choices=['amd64', 'arm64'], required=True)
    args = parser.parse_args()
    version = (REPO / 'VERSION').read_text().strip()
    out = args.out.resolve()
    out.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory(prefix='trn-browser-build-') as tmp:
        stage = Path(tmp)
        binary = stage / ('trn.exe' if args.goos == 'windows' else 'trn')
        subprocess.run([args.go, 'build', '-trimpath', '-buildvcs=false', '-ldflags=-s -w -X main.version=' + version,
                        '-o', binary, './cmd/trn'], cwd=REPO, check=True,
                       env={**os.environ, 'GOOS': args.goos, 'GOARCH': args.goarch, 'CGO_ENABLED': '0'})
        subprocess.run([sys.executable, REPO / 'extension/build.py', 'all', '--out', stage], check=True)
        sums = []
        for browser in ('chrome', 'edge', 'firefox'):
            archive = out / f'trn-extension-{version}-{browser}-{args.goos}-{args.goarch}-dev.zip'
            with ZipFile(archive, 'w', ZIP_DEFLATED) as z:
                extension = stage / browser
                for file in sorted(extension.rglob('*')):
                    if file.is_file():
                        add_file(z, file, 'extension/' + file.relative_to(extension).as_posix())
                add_file(z, binary, binary.name, executable=True)
                add_file(z, REPO / 'docs/browser-extension.md', 'INSTALL.md')
                add_file(z, REPO / 'LICENSE', 'LICENSE')
            with ZipFile(archive) as z:
                if z.testzip():
                    raise RuntimeError(f'ZIP validation failed for {archive}')
            sums.append(f'{hashlib.sha256(archive.read_bytes()).hexdigest()}  {archive.name}\n')
            print(archive)
        (out / f'SHA256SUMS-{args.goos}-{args.goarch}').write_text(''.join(sums), encoding='ascii')


if __name__ == '__main__':
    main()
