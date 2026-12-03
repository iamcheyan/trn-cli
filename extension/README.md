# trn Local Translate

Stage unpacked Chrome, Edge, and Firefox variants with Python 3:

```sh
python3 extension/build.py all --out /tmp/trn-extension
node --test extension/tests/*.test.cjs
```

Each output directory contains its browser specific Manifest V3 manifest and runtime files. Chrome and Edge use a service worker. Firefox 140 and later use background scripts and the Gecko ID `{71be9b71-fe15-492d-a05b-d29a405be20f}`.

The extension communicates with the local trn HTTP service. Start it with `trn start`; the default address is `http://127.0.0.1:47831`. Open the toolbar popup to edit **服务地址** and click **测试连接** to confirm the service and see its model. Only HTTP loopback addresses (`localhost`, `127.0.0.1`, or `[::1]`) are accepted. The service must allow the browser extension origin through CORS.

Set the source, target, text unit, and button position in the popup. Select **Enable on this tab**, then click **trn** on the page edge. Click the control beside a text unit to show or hide its translation. A sentence translation appears below its containing block, in sentence order when several are open. To translate another view, scroll and click **trn** again. The edge stop button cancels the snapshot. The toolbar popup can disable the page controls and clear the document’s cache.

Each snapshot queues up to 20 units and 8,000 Unicode code points, with a 700-code-point ceiling per unit and support for a smaller ceiling advertised by the server. Long paragraphs can be handled in sentence mode when their complete sentences fit. Capture uses top-level page text ranges and checks viewport bounds, overflow clipping, and common occlusion. Frames, shadow trees, form and editable regions, and blocks outside the current view are outside the capture scope. Page layout and occlusion checks are conservative approximations.

Only settings go into extension storage. The extension sends selected text and its source and target language to the configured loopback server; it never sends page URLs, titles, or HTML. Completed translations are cached in document memory. Translation requests have a 90 second timeout and can be canceled when the snapshot stops or the source text changes.

If the connection fails, run `trn start` and check the server address in settings. HTTP error messages from the server are shown directly. The extension does not use Native Messaging and has no native host or install script.
