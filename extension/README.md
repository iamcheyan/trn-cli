# trn Local Translate

Build unpacked Chrome, Edge, and Firefox variants with Python 3:

```sh
python3 extension/build.py all --out /tmp/trn-extension
node --test extension/tests/*.test.cjs
```

Chrome and Edge use a Manifest V3 service worker. Firefox 140 and later use background scripts and retain the Gecko ID `{71be9b71-fe15-492d-a05b-d29a405be20f}`.

The extension uses the browser’s UI language for Simplified Chinese, Japanese, and English, with English as the fallback. This is independent of the source and target languages used for translation.

Select text in a paragraph and choose **Translate selected text with trn** from the right-click menu, or use the configured keyboard shortcut. The paragraph is translated beneath the original using matching text styles. A circular progress control appears beside it while translating; when complete, the translation is shown and an arrow toggles it. Results stay on the page until you close it, so you can translate several paragraphs and compare them. The popup lets you set source and target languages, the server URL, and the shortcut, and test the connection. Some browsers cannot change a shortcut from an extension popup; in that case the popup explains how to set it in the browser’s Extensions keyboard shortcut settings. The context menu remains available in every tab.

The default local service is `http://127.0.0.1:47831`; start it with `trn start`. Only HTTP loopback addresses (`localhost`, `127.0.0.1`, or `[::1]`) are accepted. The service must allow the browser extension origin through CORS.

On a user-initiated menu or shortcut action, the extension reads the visible text of the paragraph containing the selection (or the selected text if no paragraph is available). It sends only `{text, source_lang, target_lang}` to the loopback `/translate` API; it does not read or upload page URLs, titles, HTML, form values, hidden content, or unrelated paragraphs. Each translation stays below its original paragraph until the page closes. A translated paragraph is limited to 700 Unicode code points or the smaller limit advertised by `/capabilities`.

The extension stores only settings and communicates with the local trn HTTP service. It has no content scripts, Native Messaging, page edge button, snapshot feature, or all sites host permission.
