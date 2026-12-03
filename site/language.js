(() => {
  'use strict';

  // Chinese lives in the HTML so every link and section works without JS.
  const copy = {
    en: {
      title: 'trn-cli · Offline translation for your terminal',
      description: 'Local translation between Chinese, Japanese and English. Download the runtime and model once, then translate offline with no API key. For Linux, macOS and Windows.',
      skip: 'Skip to content', nav: 'Main navigation', language: 'Page language', theme: 'Dark theme',
      download: 'Download', start: 'Quick start', models: 'Models', report: 'Test report',
      kicker: 'Local translation CLI', hero1: 'Translate offline,', hero2: 'in your terminal.',
      lede: 'Translate between Chinese, Japanese and English. Download the runtime and model once, then translate on your own CPU. No text uploads, no API key.',
      get: 'Get trn', guide: 'User guide', sample: 'Translation sample', command: 'Terminal input',
      output: 'Model output', local: 'Local inference', caption: 'Unedited output. This page does not run the model.',
      sampleLink: 'See the 0.3.2-go sample (Chinese)',
      downloadTitle: 'Download trn', downloadIntro: 'Each published v0.3.9 archive is about 14–15 MB and contains one executable. Models are not included. Includes model selection and NLLB support.',
      releaseNotes: 'Release notes and SHA-256', linux: 'glibc 2.34 or newer', macos: 'Intel and Apple silicon', apple: 'Apple silicon', windows: 'Extract and run trn.exe',
      linuxAMD: 'Download Linux x86-64 (amd64) .tar.gz', linuxARM: 'Download Linux ARM64 (arm64) .tar.gz',
      macAMD: 'Download macOS Intel (amd64) .tar.gz', macARM: 'Download macOS Apple silicon (arm64) .tar.gz',
      winAMD: 'Download Windows x86-64 (amd64) .zip', winARM: 'Download Windows ARM64 (arm64) .zip',
      update: 'Already on 0.3.3-go or later? Run trn update while online to install a newer release from GitHub, or use trn update --check to check only.',
      updateLink: 'Update guide',
      extensionNav: 'Extensions', extensionDesktop: 'Desktop browsers only', extensionTitle: 'Browser extension downloads',
      extensionIntro: 'The Linux x86-64 developer ZIPs include the extension, the trn binary and installation instructions. Run trn start first; the extension then translates through http://127.0.0.1:47831.',
      extensionDev: 'Download Linux x86-64 developer ZIP',
      extensionChromium: 'Unzip and load it in developer mode after running trn start. No store listing is available yet.',
      extensionFirefox: 'Load it temporarily after running trn start. A regular install requires a Mozilla-signed XPI.',
      extensionSafariStatus: 'No package available',
      extensionSafari: 'The macOS container app still needs an Xcode build, signing and installation testing.',
      startTitle: 'Set up once. Then go offline.',
      startIntro: 'Use -t zh, -t ja or -t en to choose the output language. For mixed text or Japanese written only in kanji, set the source explicitly with --from.',
      step1: 'Unpack into your PATH', step1Body: 'Put trn (trn.exe on Windows) in a directory on your PATH. The default TranslateGemma backend needs no preinstalled Go, Python or llama.cpp.',
      step2: 'Download the runtime and model online',
      step2Body: 'On your first TranslateGemma translation, trn downloads the CPU runtime (about 13–25 MB) and model from GitHub and Hugging Face, then checks their sizes and SHA-256 hashes. Open trn model to inspect model states and prepare one in advance:',
      step3: 'Translate offline once cached', step3Body: 'TranslateGemma text goes only to the loopback service on your machine. Pass text directly or read a UTF-8 file with --file:',
      modelsTitle: 'Start with 4B', modelsIntro: 'The two TranslateGemma models run on the CPU. These are download sizes, not minimum RAM requirements. Leave room for the context, runtime and operating system.',
      default: 'Default', optional: 'Optional',
      fast: 'Q4_K_M for everyday drafts. All six language directions were tested with the Go CLI on a Debian machine with 16 GiB of RAM.',
      large: 'Q4_K_M uses more RAM and runs more slowly on the CPU. It is not always more accurate. In an earlier Python CLI test, the model process used about 10.7 GiB, leaving little headroom on a 16 GB machine.',
      modelNote: 'Gemma starts automatically on translation. Run trn stop to stop its service and free memory.',
      modelSelection: 'Run trn model to open the interactive model manager. It shows the current model, run state and cache state; choose a model to download, switch, redownload or delete it. A selection is saved only after verification. Run trn settings to choose kana, a default target and the Chinese, Japanese or English interface.',
      nllbNote: 'trn supports nllb-600m (about 0.63 GB) and nllb-1.3b (about 1.39 GB) for noncommercial drafts under CC-BY-NC-4.0. NLLB uses CTranslate2 INT8 for offline one-shot translation. See the user guide for the Python virtual environment and TRN_PYTHON setup.',
      quality: 'Translation quality', qualityTitle: 'Fluent is not always accurate',
      qualityBody: 'The 4B tests cover all six directions. The model put a future plan in the past tense and once shortened “next Monday” to “next week”. Check dates, amounts, negations and conditions against the source in formal emails, contracts and instructions.',
      qualityNote: 'The report includes original inputs, model outputs, single-run timings and notes. It is not a standardized accuracy benchmark.',
      reportLink: 'See all 13 samples (Chinese)', licenseLabel: 'Open source and licensing',
      license: 'The CLI source is MIT-licensed. TranslateGemma weights are not bundled and are subject to the Gemma Terms of Use and Prohibited Use Policy.',
      mit: 'MIT License', terms: 'Gemma Terms of Use', policy: 'Prohibited Use Policy', projectLinks: 'Project links', source: 'Source on GitHub', release: 'Release page',
    },
    ja: {
      title: 'trn-cli · ターミナルでオフライン翻訳',
      description: '中国語・日本語・英語のローカル翻訳ツール。初回にランタイムとモデルを取得すれば、API キーなしでオフライン翻訳できます。Linux・macOS・Windows 対応。',
      skip: '本文へ移動', nav: 'メインナビゲーション', language: '表示言語', theme: 'ダークテーマ',
      download: 'ダウンロード', start: '使い方', models: 'モデル', report: '実測結果',
      kicker: 'ローカル翻訳 CLI', hero1: 'ターミナルで、', hero2: 'オフライン翻訳。',
      lede: '中国語・日本語・英語を相互に翻訳。初回にランタイムとモデルをダウンロードすれば、以降は手元の CPU で翻訳できます。テキストのアップロードも API キーも不要です。',
      get: 'trn をダウンロード', guide: '利用ガイド', sample: '翻訳サンプル', command: 'ターミナル入力',
      output: 'モデルの出力', local: 'ローカル推論', caption: 'モデル出力をそのまま掲載。このページではモデルは動作しません。',
      sampleLink: '0.3.2-go のサンプルを見る（中国語）',
      downloadTitle: 'trn のダウンロード', downloadIntro: '公開済みの v0.3.9 の配布ファイルは約 14–15 MB で、実行ファイルは 1 つ。モデルは同梱されません。モデル選択と NLLB に対応しています。',
      releaseNotes: 'リリースノートと SHA-256', linux: 'glibc 2.34 以降', macos: 'Intel / Apple シリコン', apple: 'Apple シリコン', windows: '展開して trn.exe を実行',
      linuxAMD: 'Linux x86-64 (amd64) .tar.gz をダウンロード', linuxARM: 'Linux ARM64 (arm64) .tar.gz をダウンロード',
      macAMD: 'macOS Intel (amd64) .tar.gz をダウンロード', macARM: 'macOS Apple シリコン (arm64) .tar.gz をダウンロード',
      winAMD: 'Windows x86-64 (amd64) .zip をダウンロード', winARM: 'Windows ARM64 (arm64) .zip をダウンロード',
      update: '0.3.3-go 以降をお使いの場合は、オンラインで trn update を実行すると GitHub から最新版に更新できます。確認だけなら trn update --check を使います。',
      updateLink: '更新ガイド',
      extensionNav: 'ブラウザー拡張', extensionDesktop: 'デスクトップブラウザー専用', extensionTitle: 'ブラウザー拡張機能のダウンロード',
      extensionIntro: 'Linux x86-64 向けの開発用 ZIP には拡張機能、trn 本体、インストール手順が含まれます。先に trn start を実行すると、拡張機能は http://127.0.0.1:47831 経由で翻訳します。',
      extensionDev: 'Linux x86-64 開発用 ZIP をダウンロード',
      extensionChromium: 'trn start を実行してから、展開した ZIP をデベロッパーモードで読み込みます。ストアでは未公開です。',
      extensionFirefox: 'trn start の実行後に一時読み込みできます。通常のインストールには Mozilla の署名済み XPI が必要です。',
      extensionSafariStatus: '配布パッケージなし',
      extensionSafari: 'macOS でのコンテナアプリの Xcode ビルド、署名、インストール検証が残っています。',
      startTitle: '初回だけオンライン',
      startIntro: '翻訳先は -t zh、-t ja、-t en で指定します。複数の言語が混じる文や漢字だけの日本語では、--from で原文の言語を明示してください。',
      step1: '展開して PATH に配置', step1Body: 'trn（Windows では trn.exe）を PATH の通ったディレクトリに置きます。既定の TranslateGemma では Go、Python、llama.cpp の事前インストールは不要です。',
      step2: 'オンラインでランタイムとモデルを準備',
      step2Body: '初回の TranslateGemma 翻訳時に、GitHub と Hugging Face から CPU 推論用ランタイム（約 13–25 MB）とモデルを取得し、サイズと SHA-256 を検証します。モデルは trn model の管理メニューから事前に準備できます。',
      step3: 'キャッシュ後はオフラインで翻訳', step3Body: 'TranslateGemma の入力は同じ端末のループバックサービスにだけ送られます。直接テキストを渡すか、--file で UTF-8 ファイルを指定します。',
      modelsTitle: 'まずは 4B から', modelsIntro: '2 つの TranslateGemma モデルは CPU で動作します。以下はダウンロードサイズであり、最小メモリ要件ではありません。コンテキスト、ランタイム、OS 用のメモリも必要です。',
      default: '既定', optional: 'オプション',
      fast: 'Q4_K_M。日常の下訳向け。Go 版では、メモリ 16 GiB の Debian マシンで 6 方向の翻訳を実測しました。',
      large: 'Q4_K_M。より多くのメモリを必要とし、CPU での推論も遅くなります。常に精度が上がるわけではありません。旧 Python 版の実測ではモデルのプロセスが約 10.7 GiB を使用し、16 GB のマシンでは余裕が少なめでした。',
      modelNote: 'Gemma は翻訳時に自動で起動します。trn stop でサービスを停止し、メモリを解放できます。',
      modelSelection: 'trn model で対話式モデル管理メニューを開きます。現在のモデル、実行状態、キャッシュ状態を表示し、ダウンロード、切り替え、再取得、削除を選べます。検証後に選択を保存します。trn settings で読み仮名、既定の翻訳先、中文・日本語・英語の表示言語を設定できます。',
      nllbNote: 'trn は nllb-600m（約 0.63 GB）と nllb-1.3b（約 1.39 GB）に対応しています。CC-BY-NC-4.0 で、非商用の下訳向けです。CTranslate2 INT8 でオフラインの単発翻訳を行います。Python 仮想環境と TRN_PYTHON の設定は利用ガイドを参照してください。',
      quality: '翻訳品質', qualityTitle: '流暢でも、正確とは限らない',
      qualityBody: '4B の実測は 3 言語間の 6 方向を対象としています。未来の予定を過去形に訳した例や、「来週月曜」から曜日が抜けた例がありました。正式なメール、契約書、作業指示では、日付・金額・否定・条件を原文と照合してください。',
      qualityNote: 'レポートでは原文、モデル出力、各回の処理時間、所見を公開しています。標準化された精度評価ではありません。',
      reportLink: '全 13 件の実測を見る（中国語）', licenseLabel: 'オープンソースとライセンス',
      license: 'CLI のソースコードは MIT ライセンスです。TranslateGemma の重みは同梱されず、Gemma の利用規約と禁止用途ポリシーが適用されます。',
      mit: 'MIT ライセンス', terms: 'Gemma 利用規約', policy: '禁止用途ポリシー', projectLinks: 'プロジェクトリンク', source: 'GitHub のソースコード', release: 'リリースページ',
    },
  };

  const root = document.documentElement;
  const select = document.querySelector('#language');
  const storageKey = 'trn-language';
  const fields = [...document.querySelectorAll('[data-copy]')].map(node => {
    const attr = node.dataset.attr;
    return { node, attr, key: node.dataset.copy, zh: attr ? node.getAttribute(attr) : node.textContent };
  });

  const guides = {
    'zh-CN': { file: 'guide.zh-CN.md', update: '更新程序' },
    en: { file: 'guide.en.md', update: 'update-trn' },
    ja: { file: 'guide.ja.md', update: 'trn-の更新' },
  };
  const guideLinks = [...document.querySelectorAll('a[data-guide]')];
  const guideDirectory = new URL('.', guideLinks[0].href);

  function apply(locale) {
    root.lang = select.value = locale;
    const guide = guides[locale];
    for (const link of guideLinks) {
      const url = new URL(guide.file, guideDirectory);
      if (link.dataset.guide === 'update') url.hash = guide.update;
      link.href = url.href;
      link.hreflang = locale;
    }
    const strings = copy[locale];
    for (const { node, attr, key, zh } of fields) {
      const value = strings?.[key] ?? zh;
      if (attr) node.setAttribute(attr, value);
      else node.textContent = value;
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
