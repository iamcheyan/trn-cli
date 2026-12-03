# trn Local Translate

Stage the unpacked Chrome, Edge, and Firefox variants with Python 3.

```sh
python3 extension/build.py all --out /tmp/trn-extension
node --test extension/tests/*.test.cjs
```

Each output directory contains its browser-specific Manifest V3 manifest and runtime files. Chrome and Edge use a service worker. Firefox 140 and later use background scripts and the Gecko ID `{71be9b71-fe15-492d-a05b-d29a405be20f}`. The local `com.trn.bridge` registration must allow the actual extension ID for the browser and build being tested.

Open the toolbar popup to set the source, target, text unit, and button position. Select **Enable on this tab**, then click **trn** on the page edge. Click the control beside a text unit to show or hide its translation. A sentence translation appears below its containing block, in sentence order when several are open. To translate another view, scroll and click **trn** again. The edge stop button cancels the snapshot. The toolbar popup can disable the page controls and clear the document’s cache.

Each snapshot queues up to 20 units and 8,000 Unicode code points, with a 700-code-point ceiling per unit and support for a smaller ceiling advertised by the bridge. Long paragraphs can be handled in sentence mode when their complete sentences fit. Capture uses top-level page text ranges and checks viewport bounds, overflow clipping, and common occlusion. Frames, shadow trees, form and editable regions, and blocks outside the current view are outside the capture scope. Page layout and occlusion checks are conservative approximations.

Only settings go into extension storage. Selected text goes to the local native bridge, and completed translations are cached in document memory. Capabilities use a one-shot native message. Each translation uses one native port with a timeout so the extension can disconnect it on cancellation. The extension has no HTTP host permissions or upload path.

## Chromium smoke test

With Node 22+, Xvfb, xdotool, and a running local model, use the browser binary and a trn executable with browser-host support:

```sh
xvfb-run -a node extension/tests/chromium-e2e.mjs chrome /path/to/chrome /path/to/trn
xvfb-run -a node extension/tests/chromium-e2e.mjs edge /path/to/msedge /path/to/trn
```

The harness uses temporary profiles and host registrations. The Chrome run opens the toolbar action and exercises `activeTab`. The Edge run uses the popup in an extension tab with a test-only permission for the loopback fixture.

## Firefox real-model smoke test on Debian

Use Python 3.11+, Firefox ESR 140+, Xvfb, xauth, xfwm4, and xdotool. The test uses the Firefox Linux development ZIP and an already-running TranslateGemma server at `127.0.0.1:47831`. Run it separately from other browser smoke tests to make the backend requests easy to identify.

```sh
(cd dist/browser && sha256sum --ignore-missing -c SHA256SUMS-linux-amd64)
xvfb-run -a -s '-screen 0 1280x900x24' python3 -u extension/tests/firefox-e2e.py \
  dist/browser/trn-extension-0.3.5-firefox-linux-amd64-dev.zip
```

The harness temporarily loads the packaged extension and registers the packaged native host in a disposable home and Firefox profile. It opens the toolbar popup using xdotool, enables the loopback fixture, and runs one translation of `Good morning.` into Chinese. It prints the ZIP digest, Firefox version, add-on ID, and rendered translation. The packaged host makes two `GET /props` capability checks and one `POST /v1/chat/completions` translation request. When HTTP access logging is enabled, verify these counts in the server log.
