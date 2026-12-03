(() => {
  'use strict';

  // Chinese lives in the HTML so every link and section works without JS.
  const copy = {
    en: {
      title: 'trn-cli · Offline translation for your terminal',
      description: 'Local translation between Chinese, Japanese and English. trn prepares the runtime and model automatically on first use, then translates offline on your computer.',
      skip: 'Skip to content', nav: 'Main navigation', language: 'Page language', theme: 'Dark theme',
      download: 'Download', start: 'Quick start', report: 'Test report',
      kicker: 'Local translation CLI', hero1: 'Translate offline,', hero2: 'in your terminal.',
      lede: 'Translate between Chinese, Japanese and English. trn prepares the runtime and model automatically on first use, then translates on your own CPU. No text uploads, no API key.',
      get: 'Get trn', guide: 'User guide', sample: 'Translation sample', command: 'Terminal input',
      output: 'Model output', local: 'Local inference', caption: 'Unedited output. This page does not run the model.',
      sampleLink: 'See the 0.3.2-go sample',
      downloadTitle: 'Download trn', downloadIntro: 'Each published v0.3.9 archive is about 14–15 MB and contains one executable. The runtime and selected model are prepared automatically on first use.',
      releaseNotes: 'Release notes and SHA-256', linux: '`glibc 2.34` or newer', macos: 'Intel and Apple silicon', apple: 'Apple silicon', windows: 'Extract and run `trn.exe`',
      linuxAMD: 'Download Linux x86-64 (amd64) .tar.gz', linuxARM: 'Download Linux ARM64 (arm64) .tar.gz',
      macAMD: 'Download macOS Intel (amd64) .tar.gz', macARM: 'Download macOS Apple silicon (arm64) .tar.gz',
      winAMD: 'Download Windows x86-64 (amd64) .zip', winARM: 'Download Windows ARM64 (arm64) .zip',
      update: 'Already on `0.3.3-go` or later? Run `trn update` while online to install a newer release from GitHub, or use `trn update --check` to check only.',
      updateLink: 'Update guide',
      extensionNav: 'Extensions', extensionDesktop: 'Desktop browsers', extensionTitle: 'See translations on the page',
      extensionIntro: 'Connect to the local service, select text on a web page or in an email, then right-click and choose “Translate selected text with trn”. The result appears in a popup beside your selection.',
      extensionCaption: 'New extension preview. Select text, translate from the context menu, and read the result in a popup.',
      extensionVersionNote: 'Right-click translation is available in the new extension. The v0.3.9 packages below are the previous version. The guide explains how to try the new extension.',
      extensionGuide: 'Extension installation and usage guide', extensionDev: 'Download Linux x86-64 developer ZIP',
      extensionChromium: 'Unzip and load it in developer mode after running `trn start`. No store listing is available yet.',
      extensionFirefox: 'Load it temporarily after running `trn start`. A regular install requires a Mozilla-signed XPI.',
      extensionSafariStatus: 'No package available',
      extensionSafari: 'The macOS container app still needs an Xcode build, signing and installation testing.',
      startTitle: 'Set up once. Then go offline.',
      startIntro: 'Use `-t zh`, `-t ja` or `-t en` to choose the output language. For mixed text or Japanese written only in kanji, set the source explicitly with `--from`.',
      step1: 'Unpack into your `PATH`', step1Body: 'Put `trn` (`trn.exe` on Windows) in a directory on your `PATH`. The default TranslateGemma backend needs no preinstalled Go, Python or llama.cpp.',
      step2: 'Stay online for the first translation',
      step2Body: 'trn automatically downloads and verifies the runtime and selected model. No manual download is needed.',
      step3: 'Translate offline after setup', step3Body: 'TranslateGemma text goes only to the loopback service on your machine. Pass text directly or read a UTF-8 file with `--file`:',

      quality: 'Translation quality', qualityTitle: 'Lightweight translation for everyday use',
      qualityBody: 'The default 4B model balances size, speed, and translation quality for everyday reading and drafting. Our CPU tests covered all six directions between Chinese, Japanese, and English. Once the model was loaded, short sentences took a few seconds each.',
      qualityNote: 'The report includes 13 examples, from short sentences to a four-paragraph document. Compare each original with the unedited model output, alongside timings and review notes.',
      reportLink: 'See all 13 samples', licenseLabel: 'Open source and licensing',
      license: 'The CLI source is MIT-licensed. TranslateGemma weights are not bundled and are subject to the Gemma Terms of Use and Prohibited Use Policy.',
      mit: 'MIT License', terms: 'Gemma Terms of Use', policy: 'Prohibited Use Policy', projectLinks: 'Project links', source: 'Source on GitHub', release: 'Release page',
    },
    ja: {
      title: 'trn-cli · ターミナルでオフライン翻訳',
      description: '中国語・日本語・英語のローカル翻訳ツール。初回利用時にランタイムとモデルを自動準備し、その後はオフラインで翻訳できます。',
      skip: '本文へ移動', nav: 'メインナビゲーション', language: '表示言語', theme: 'ダークテーマ',
      download: 'ダウンロード', start: '使い方', report: '実測結果',
      kicker: 'ローカル翻訳 CLI', hero1: 'ターミナルで、', hero2: 'オフライン翻訳。',
      lede: '中国語・日本語・英語を相互に翻訳。初回利用時にランタイムとモデルを自動準備し、以降は手元の CPU で翻訳できます。テキストのアップロードも API キーも不要です。',
      get: 'trn をダウンロード', guide: '利用ガイド', sample: '翻訳サンプル', command: 'ターミナル入力',
      output: 'モデルの出力', local: 'ローカル推論', caption: 'モデル出力をそのまま掲載。このページではモデルは動作しません。',
      sampleLink: '0.3.2-go のサンプルを見る',
      downloadTitle: 'trn のダウンロード', downloadIntro: '公開済みの v0.3.9 の配布ファイルは約 14–15 MB で、実行ファイルは 1 つ。ランタイムと選択したモデルは初回利用時に自動準備されます。',
      releaseNotes: 'リリースノートと SHA-256', linux: '`glibc 2.34` 以降', macos: 'Intel / Apple シリコン', apple: 'Apple シリコン', windows: '展開して `trn.exe` を実行',
      linuxAMD: 'Linux x86-64 (amd64) .tar.gz をダウンロード', linuxARM: 'Linux ARM64 (arm64) .tar.gz をダウンロード',
      macAMD: 'macOS Intel (amd64) .tar.gz をダウンロード', macARM: 'macOS Apple シリコン (arm64) .tar.gz をダウンロード',
      winAMD: 'Windows x86-64 (amd64) .zip をダウンロード', winARM: 'Windows ARM64 (arm64) .zip をダウンロード',
      update: '`0.3.3-go` 以降をお使いの場合は、オンラインで `trn update` を実行すると GitHub から最新版に更新できます。確認だけなら `trn update --check` を使います。',
      updateLink: '更新ガイド',
      extensionNav: 'ブラウザー拡張', extensionDesktop: 'デスクトップブラウザー', extensionTitle: 'ページ上で、そのまま翻訳',
      extensionIntro: 'ローカルサービスに接続したら、ウェブページやメールの文章を選択して右クリックし、「Translate selected text with trn」を選びます。選択範囲の近くに訳文が表示されます。',
      extensionCaption: '新版の使用例。文章を選択し、右クリックメニューで翻訳すると、ポップアップに訳文が表示されます。',
      extensionVersionNote: '右クリック翻訳は新版の機能です。下の v0.3.9 は旧版です。新版の試し方はガイドをご覧ください。',
      extensionGuide: '拡張機能のインストールと使い方', extensionDev: 'Linux x86-64 開発用 ZIP をダウンロード',
      extensionChromium: '`trn start` を実行してから、展開した ZIP をデベロッパーモードで読み込みます。ストアでは未公開です。',
      extensionFirefox: '`trn start` の実行後に一時読み込みできます。通常のインストールには Mozilla の署名済み XPI が必要です。',
      extensionSafariStatus: '配布パッケージなし',
      extensionSafari: 'macOS でのコンテナアプリの Xcode ビルド、署名、インストール検証が残っています。',
      startTitle: '初回だけオンライン',
      startIntro: '翻訳先は `-t zh`、`-t ja`、`-t en` で指定します。複数の言語が混じる文や漢字だけの日本語では、`--from` で原文の言語を明示してください。',
      step1: '展開して `PATH` に配置', step1Body: '`trn`（Windows では `trn.exe`）を `PATH` の通ったディレクトリに置きます。既定の TranslateGemma では Go、Python、llama.cpp の事前インストールは不要です。',
      step2: '初回の翻訳はオンラインで',
      step2Body: 'ランタイムと選択したモデルは trn が自動で取得・検証します。手動で取得する必要はありません。',
      step3: '準備後はオフラインで翻訳', step3Body: 'TranslateGemma の入力は同じ端末のループバックサービスにだけ送られます。直接テキストを渡すか、`--file` で UTF-8 ファイルを指定します。',

      quality: '翻訳品質', qualityTitle: '日常使いに適した軽量翻訳',
      qualityBody: '標準の 4B モデルは、サイズ・速度・訳文の質のバランスを重視しており、日常の読解や下訳に適しています。CPU で中日英の全 6 方向を実測したところ、モデルの読み込み後は短文 1 件を数秒で翻訳できました。',
      qualityNote: 'レポートには、短文から 4 段落の長文まで、計 13 件を掲載しています。原文と手を加えていないモデル出力を、処理時間や所見とあわせて確認できます。',
      reportLink: '全 13 件の実測を見る', licenseLabel: 'オープンソースとライセンス',
      license: 'CLI のソースコードは MIT ライセンスです。TranslateGemma の重みは同梱されず、Gemma の利用規約と禁止用途ポリシーが適用されます。',
      mit: 'MIT ライセンス', terms: 'Gemma 利用規約', policy: '禁止用途ポリシー', projectLinks: 'プロジェクトリンク', source: 'GitHub のソースコード', release: 'リリースページ',
    },
  };

  const root = document.documentElement;
  const select = document.querySelector('#language');
  const storageKey = 'trn-language';
  const fields = [...document.querySelectorAll('[data-copy]')].map(node => {
    const attr = node.dataset.attr;
    const code = node.hasAttribute('data-code');
    const zh = code ? [...node.childNodes] : attr ? node.getAttribute(attr) : node.textContent;
    return { node, attr, code, key: node.dataset.copy, zh };
  });

  const guides = {
    'zh-CN': { file: 'guide.zh-CN.md', update: '更新程序' },
    en: { file: 'guide.en.md', update: 'update-trn' },
    ja: { file: 'guide.ja.md', update: 'trn-の更新' },
  };
  const guideLinks = [...document.querySelectorAll('a[data-guide]')];
  const guideDirectory = new URL('.', guideLinks[0].href);

  const reports = [...document.querySelectorAll('a[data-report]')].map(link => ({ link, hash: link.hash }));

  const extensionGuide = document.querySelector('[data-extension-guide]');

  function apply(locale) {
    root.lang = select.value = locale;
    if (extensionGuide) {
      extensionGuide.href = locale === 'zh-CN' ? './extension/' : `./extension/${locale}/`;
      extensionGuide.hreflang = locale;
    }
    const reportPath = locale === 'zh-CN' ? './report/' : `./report/${locale}/`;
    for (const { link, hash } of reports) {
      link.href = reportPath + hash;
      link.hreflang = locale;
    }
    const guide = guides[locale];
    for (const link of guideLinks) {
      const url = new URL(guide.file, guideDirectory);
      if (link.dataset.guide === 'update') url.hash = guide.update;
      link.href = url.href;
      link.hreflang = locale;
    }
    const strings = copy[locale];
    for (const { node, attr, code, key, zh } of fields) {
      const translated = strings?.[key];
      if (code) {
        const children = translated === undefined ? zh : translated.split(/`([^`]+)`/g).map((part, index) => {
          if (index % 2 === 0) return part;
          const token = document.createElement('code');
          token.textContent = part;
          return token;
        });
        node.replaceChildren(...children);
      } else if (attr) node.setAttribute(attr, translated ?? zh);
      else node.textContent = translated ?? zh;
    }
  }

  let saved;
  try { saved = localStorage.getItem(storageKey); } catch { /* Storage may be blocked. */ }
  const valid = ['zh-CN', 'en', 'ja'];
  const preferred = (navigator.languages || [navigator.language])
    .map(tag => tag.toLowerCase().split('-')[0])
    .find(tag => ['zh', 'en', 'ja'].includes(tag));
  const initial = preferred === 'en' || preferred === 'ja' ? preferred : 'zh-CN';
  apply(valid.includes(saved) ? saved : initial);
  select.addEventListener('change', () => {
    apply(select.value);
    try { localStorage.setItem(storageKey, select.value); } catch { /* Still applies for this view. */ }
  });
  select.closest('.locale').hidden = false;
})();
