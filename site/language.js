(() => {
  'use strict';

  // Chinese lives in the HTML so every link and section works without JS.
  const copy = {
    en: {
      title: 'trn-cli · Offline translation for your terminal',
      description: 'Local translation between Chinese, Japanese and English. Download a model through trn model, then translate offline on your computer.',
      skip: 'Skip to content', nav: 'Main navigation', language: 'Page language', theme: 'Dark theme',
      download: 'Download', start: 'Quick start', report: 'Four-model test',
      kicker: 'Local translation CLI', hero1: 'Translate offline,', hero2: 'in your terminal.',
      lede: 'Translate between Chinese, Japanese and English. Choose and download a model before your first translation. Translation runs on your own CPU. No text uploads, no API key.',
      get: 'Get trn', guide: 'User guide', sample: 'Translation sample', command: 'Terminal input',
      output: 'Model output', local: 'Local inference', caption: 'Unedited output. This page does not run the model.',
      sampleLink: 'See all four models for S1',
      downloadTitle: 'Download trn', downloadIntro: 'Each v0.3.10 CLI archive contains one executable and is about 14–15 MB.',
      releaseNotes: 'Release notes and SHA-256', linux: '`glibc 2.34` or newer', macos: 'Intel and Apple silicon', apple: 'Apple silicon', windows: 'Extract and run `trn.exe`',
      linuxAMD: 'Download Linux x86-64 (amd64) .tar.gz', linuxARM: 'Download Linux ARM64 (arm64) .tar.gz',
      macAMD: 'Download macOS Intel (amd64) .tar.gz', macARM: 'Download macOS Apple silicon (arm64) .tar.gz',
      winAMD: 'Download Windows x86-64 (amd64) .zip', winARM: 'Download Windows ARM64 (arm64) .zip',
      update: 'Already on `0.3.3-go` or later? Run `trn update` while online to install a newer release from GitHub, or use `trn update --check` to check only.',
      updateLink: 'Update guide',
      extensionNav: 'Extensions', extensionDesktop: 'Desktop browsers', extensionTitle: 'See translations on the page',
      extensionIntro: 'Connect to the local service, select text on a web page or in an email, then right-click and choose “Translate selected text with trn”. The result appears in a popup beside your selection.',
      extensionCaption: 'New extension preview. Select text, translate from the context menu, and read the result in a popup.',
      extensionVersionNote: 'The prebuilt v0.3.10 developer ZIPs include right-click translation and the matching Linux x86-64 CLI.',
      extensionGuide: 'Extension installation and usage guide', extensionDev: 'Download Linux x86-64 developer ZIP',
      extensionChromium: 'Extract the ZIP and load the `extension/` folder in developer mode. Browser policy may block developer installs.',
      extensionFirefox: 'Temporarily load `extension/manifest.json` and repeat after each browser restart.',
      extensionSafariStatus: 'No package available',
      extensionSafari: 'The macOS container app still needs an Xcode build, signing and installation testing.',
      startTitle: 'Set up once. Then go offline.',
      startIntro: 'Choose the output with `-t zh|ja|en`. The development build adds `trn -t auto` for mixed text and shows both English readings for ambiguous Han characters.',
      step1: 'Unpack into your `PATH`', step1Body: 'Put `trn` (`trn.exe` on Windows) in a directory on your `PATH`. The default TranslateGemma backend needs no preinstalled Go, Python or llama.cpp.',
      step2: 'Download a model while online',
      step2Body: 'Run `trn model`, use ↑/↓ and Enter to choose a model, then select Download and use. Run `trn settings` to change translation preferences.',
      step3: 'Translate offline after setup', step3Body: 'TranslateGemma text goes only to the loopback service on your machine. Pass text directly or read a UTF-8 file with `--file`:',

      quality: 'Translation quality', qualityTitle: 'Lightweight translation for everyday use',
      qualityBody: 'Four local models were tested on the same Ryzen 9 5900HX Linux computer with 64 GB RAM, using all 13 Chinese, Japanese and English examples already on this site. The report shows each original, unedited translation, time and peak memory, with separate rankings for quality, speed and resource use.',
      qualityNote: 'The set covers six translation directions, short and long sentences, single paragraphs and a four-paragraph document. Semantic review calls out omissions, mistranslations and repetition.',
      reportLink: 'Compare the four models, all 104 outputs and rankings', licenseLabel: 'Open source and licensing',
      license: 'The CLI source is MIT-licensed. TranslateGemma weights are not bundled and are subject to the Gemma Terms of Use and Prohibited Use Policy.',
      mit: 'MIT License', terms: 'Gemma Terms of Use', policy: 'Prohibited Use Policy', projectLinks: 'Project links', source: 'Source on GitHub', release: 'Release page',
    },
    ja: {
      title: 'trn-cli · ターミナルでオフライン翻訳',
      description: '中国語・日本語・英語のローカル翻訳ツール。trn model でモデルを取得すれば、オフラインで翻訳できます。',
      skip: '本文へ移動', nav: 'メインナビゲーション', language: '表示言語', theme: 'ダークテーマ',
      download: 'ダウンロード', start: '使い方', report: '4 モデル実測',
      kicker: 'ローカル翻訳 CLI', hero1: 'ターミナルで、', hero2: 'オフライン翻訳。',
      lede: '中国語・日本語・英語を相互に翻訳。最初にモデルを選んでダウンロードすると、手元の CPU で翻訳できます。テキストのアップロードも API キーも不要です。',
      get: 'trn をダウンロード', guide: '利用ガイド', sample: '翻訳サンプル', command: 'ターミナル入力',
      output: 'モデルの出力', local: 'ローカル推論', caption: 'モデル出力をそのまま掲載。このページではモデルは動作しません。',
      sampleLink: 'S1 の 4 モデル結果を見る',
      downloadTitle: 'trn のダウンロード', downloadIntro: 'v0.3.10 の CLI 配布ファイルは約 14–15 MB で、実行ファイルが 1 つ入っています。',
      releaseNotes: 'リリースノートと SHA-256', linux: '`glibc 2.34` 以降', macos: 'Intel / Apple シリコン', apple: 'Apple シリコン', windows: '展開して `trn.exe` を実行',
      linuxAMD: 'Linux x86-64 (amd64) .tar.gz をダウンロード', linuxARM: 'Linux ARM64 (arm64) .tar.gz をダウンロード',
      macAMD: 'macOS Intel (amd64) .tar.gz をダウンロード', macARM: 'macOS Apple シリコン (arm64) .tar.gz をダウンロード',
      winAMD: 'Windows x86-64 (amd64) .zip をダウンロード', winARM: 'Windows ARM64 (arm64) .zip をダウンロード',
      update: '`0.3.3-go` 以降をお使いの場合は、オンラインで `trn update` を実行すると GitHub から最新版に更新できます。確認だけなら `trn update --check` を使います。',
      updateLink: '更新ガイド',
      extensionNav: 'ブラウザー拡張', extensionDesktop: 'デスクトップブラウザー', extensionTitle: 'ページ上で、そのまま翻訳',
      extensionIntro: 'ローカルサービスに接続したら、ウェブページやメールの文章を選択して右クリックし、「Translate selected text with trn」を選びます。選択範囲の近くに訳文が表示されます。',
      extensionCaption: '新版の使用例。文章を選択し、右クリックメニューで翻訳すると、ポップアップに訳文が表示されます。',
      extensionVersionNote: 'ビルド済みの v0.3.10 開発用 ZIP には、右クリック翻訳に対応した拡張機能と Linux x86-64 用の CLI が入っています。',
      extensionGuide: '拡張機能のインストールと使い方', extensionDev: 'Linux x86-64 開発用 ZIP をダウンロード',
      extensionChromium: 'ZIP を展開し、デベロッパーモードで `extension/` フォルダーを読み込みます。ブラウザーのポリシーにより制限される場合があります。',
      extensionFirefox: '`extension/manifest.json` を一時的に読み込みます。ブラウザーを再起動したら再度読み込んでください。',
      extensionSafariStatus: '配布パッケージなし',
      extensionSafari: 'macOS でのコンテナアプリの Xcode ビルド、署名、インストール検証が残っています。',
      startTitle: '初回だけオンライン',
      startIntro: '翻訳先は `-t zh|ja|en` で指定します。開発版の `trn -t auto` は混在文に対応し、判別しにくい漢字には中国語・日本語それぞれの英訳を表示します。',
      step1: '展開して `PATH` に配置', step1Body: '`trn`（Windows では `trn.exe`）を `PATH` の通ったディレクトリに置きます。既定の TranslateGemma では Go、Python、llama.cpp の事前インストールは不要です。',
      step2: 'オンラインでモデルを準備',
      step2Body: '`trn model` を実行し、↑/↓ と Enter でモデルを選んで「ダウンロードして選択」を実行します。翻訳に関する設定は `trn settings` で変更できます。',
      step3: '準備後はオフラインで翻訳', step3Body: 'TranslateGemma の入力は同じ端末のループバックサービスにだけ送られます。直接テキストを渡すか、`--file` で UTF-8 ファイルを指定します。',

      quality: '翻訳品質', qualityTitle: '日常使いに適した軽量翻訳',
      qualityBody: '4 種類のローカルモデルを、64 GB RAM 搭載の Ryzen 9 5900HX Linux マシンで、サイト既存の中国語・日本語・英語 13 サンプルすべてを使って比較しました。原文、未編集の出力、時間、ピークメモリを並べ、品質・速度・リソースを別々に順位付けしています。',
      qualityNote: '6 方向の翻訳、短文・長文・単段落・4 段落の長文を収録。意味の欠落、誤訳、重複は人が確認して記載しています。',
      reportLink: '4 モデルの 104 出力と順位を見る', licenseLabel: 'オープンソースとライセンス',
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

  const extensionGuide = document.querySelector('[data-extension-guide]');

  function apply(locale) {
    root.lang = select.value = locale;
    if (extensionGuide) {
      extensionGuide.href = locale === 'zh-CN' ? './extension/' : `./extension/${locale}/`;
      extensionGuide.hreflang = locale;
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
