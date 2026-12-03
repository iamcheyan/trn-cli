# trn-cli 利用ガイド

[简体中文](guide.zh-CN.md) · [English](guide.en.md) · **日本語**

`trn` は、中国語・日本語・英語を手元のコンピューターで相互に翻訳するコマンドラインツールです。配布物は単体の実行ファイルです。既定の TranslateGemma を使う場合、Go、Python、llama.cpp、コンパイラーの事前インストールや API キーは不要です。初回の翻訳時にランタイムとモデルをダウンロードして検証します。キャッシュの準備ができれば、以降はオフラインで翻訳できます。

このガイドは、モデル選択の保存と NLLB に対応する v0.3.9 を対象としています。

- [リリースのバージョンファイル（`VERSION`）](../VERSION)
- [v0.3.9 のダウンロード](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.9)
- [翻訳の実測レポート（中国語）](translation-report-0.3.2.md)

## 1. インストール

OS と CPU に合った v0.3.9 の配布ファイルを選びます。ソースからビルドするには、Go 1.24 以降でリポジトリのルートから `go build -o trn ./cmd/trn` を実行します。Windows では `-o trn.exe` を指定します。

| OS | アーキテクチャ | 配布ファイル |
|---|---|---|
| Linux | x86-64 | `trn-0.3.9-linux-amd64.tar.gz` |
| Linux | ARM64 | `trn-0.3.9-linux-arm64.tar.gz` |
| macOS | Intel | `trn-0.3.9-darwin-amd64.tar.gz` |
| macOS | Apple シリコン | `trn-0.3.9-darwin-arm64.tar.gz` |
| Windows | x86-64 | `trn-0.3.9-windows-amd64.zip` |
| Windows | ARM64 | `trn-0.3.9-windows-arm64.zip` |

展開した `trn`（Windows では `trn.exe`）を実行します。どのディレクトリからでも呼び出せるように、実行ファイルを `PATH` の通った場所に置いてください。リリースには各配布ファイルに対応する `.SHA256SUMS` が付属します。Linux では `sha256sum`、macOS では `shasum -a 256`、PowerShell では `Get-FileHash -Algorithm SHA256` に配布ファイル名を渡し、結果を照合できます。

Linux の TranslateGemma ランタイムには glibc 2.34 以降が必要です。Debian 12 や Ubuntu 22.04 はこの条件を満たします。

### trn の更新

```sh
trn update --check  # 新版の有無だけを確認
trn update          # 新版をダウンロードして実行ファイルを置き換える
```

`trn update` は、GitHub Releases から新しいバージョンを探します。プレリリースも対象ですが、下書きとバージョン番号のないビルドは除外します。`0.3.5` 以降は `vX.Y.Z` タグを使います。`0.3.3-go` と `0.3.4-go` からも、互換リリースを使って最新版に直接更新できます。OS と CPU に合う配布ファイルを選び、サイズと SHA-256 を検証してから実行ファイルを置き換えます。Linux と macOS では通常のファイル権限を維持し、所有者の実行権限を確保します。Windows では旧 `.exe` をバックアップします。コマンド終了後は、表示されたバックアップ先のディレクトリを削除できます。

更新にはネット接続とインストール先への書き込み権限が必要です。GitHub ログインや API キーは不要です。コマンドは現在の権限で実行され、モデルのキャッシュはそのまま利用できます。インストール先に書き込めない場合は、元の手順で手動更新するか、書き込めるディレクトリに `trn` を置いてください。パッケージマネージャーでインストールした場合は、同じ方法で更新してください。`0.3.2-go` 以前をお使いの場合は、新版を一度手動でダウンロードして展開してください。

## 2. 初回起動とモデルの準備

インターネットに接続した状態で翻訳を実行します。

```sh
trn -t ja "今天工作完成了"
```

`trn` は実行環境に合う llama.cpp の CPU 推論用ランタイム（約 13–25 MB）と、既定の TranslateGemma 4B Q4_K_M モデル（約 2.49 GB）を取得します。予定されたサイズと SHA-256 が一致することを確認してから、ローカルのモデルサービスを起動し、翻訳します。

モデルの既定の保存先は `~/.cache/trn/models/` です。Windows では `%LOCALAPPDATA%\trn\models\` に保存します。取得時には GitHub と Hugging Face に接続できる必要があります。次回からはキャッシュを再利用します。サービスの起動時にはモデルをメモリに読み込むため、CPU によっては数十秒かかることがあります。

キャッシュの準備が済めば、ネット接続を切っても翻訳できます。TranslateGemma の入力テキストは同じ端末の `127.0.0.1` で動く推論サービスにだけ送られます。

## 3. よく使うコマンド

```sh
# テキストを翻訳する。必要に応じて原文の言語も指定する
trn -t ja "今天工作完成了"
trn --from ja -t zh "お先に失礼します。"

# UTF-8 ファイルを指定するか、標準入力で渡す
trn --from en -t zh --file article.txt
cat article.txt | trn --from zh -t en

# 対話形式でモデルを選ぶか、12B を直接指定する
trn model
trn model gemma-12b

# モデルと保存先、ローカルのメタデータを表示する
trn models
trn version

# 選択中のモデルを準備するか、選択を変えずに指定のモデルを準備する
trn download
trn download nllb-600m

# 選択中、または指定したモデルのキャッシュを削除する
trn remove
trn remove nllb-600m

# 選択中、または指定した Gemma を起動する
trn start
trn start gemma-4b
trn status
trn stop
```

引数なしで `trn` を実行すると、コマンド一覧・オプション・例を含むヘルプを表示します。サブコマンドは先頭のハイフンを付けません: `trn model`、`trn download`、`trn start`、`trn update`、`trn settings`。以前の `trn -model`、`trn -v`、`trn download -model ID` も動作しますが、ドキュメントはサブコマンド表記に統一しています。

ID なしの `trn model` は CLI の標準入力プロンプトを使います。ターミナルでモデルの番号を入力してください。番号でも ID でも、準備が成功した場合にだけ選択が保存されます。モデル選択と `download` はモデルファイルの準備までを行います。NLLB の重みは Python の依存関係がなくてもダウンロードと検証ができ、依存関係の不足は翻訳時に通知されます。Gemma サービスは翻訳時に自動で起動します。手動で起動する場合は `trn start` を使います。`start`、`status`、`stop` は Gemma サービス専用です。NLLB は常駐サービスを起動しません。

### 翻訳オプション

| オプション | 用途 |
|---|---|
| `-t` | 翻訳先の言語（必須）。`zh`、`ja`、`en` のいずれか。 |
| `--from` | 原文の言語。`zh`、`ja`、`en` のいずれか。複数の言語が混ざる場合は明示する。 |
| `--file` | UTF-8 のテキストファイルを読み込む。 |
| `--no-kana` | 今回の読み仮名表示を無効にする。 |

### CLI の設定を保存する

`trn settings` で設定を確認できます。`trn settings set kana on` または `trn settings set kana off` で読み仮名を切り替えます。既定では有効です。日本語への翻訳では訳文の漢字に読み仮名が付きます。日本語から中国語への翻訳では、読み仮名付きの原文を標準エラー出力に、中国語訳を標準出力に表示します。今回だけ無効にするには `--no-kana` を指定します。

`trn settings set target ja` で既定の訳文言語を保存できます。`zh`、`ja`、`en` に対応し、`none` で解除します。明示的に指定した `-t` が優先されます。

## 4. モデルの選び方とハードウェア

| モデル ID | モデル | 選び方 |
|---|---|---|
| `gemma-4b`（既定） | TranslateGemma 4B Q4_K_M、約 2.49 GB | 一般的な CPU では、まずこちらを試してください。 |
| `gemma-12b` | TranslateGemma 12B Q4_K_M、約 7.30 GB | 複雑な文脈向け。CPU での推論は遅く、必要なメモリも増えます。常に精度が上がるとは限りません。 |
| `nllb-600m` | NLLB-200 distilled 600M、CTranslate2 INT8、約 0.63 GB | 下訳向け。 |
| `nllb-1.3b` | NLLB-200 distilled 1.3B、CTranslate2 INT8、約 1.39 GB | 下訳向け。 |

実行時は、モデルに加えてランタイム、翻訳のコンテキスト、OS のためのメモリも必要です。`trn stop` で Gemma の常駐サービスを停止し、そのメモリを解放できます。NLLB は常駐サービスを使わず、翻訳ごとにオフラインで推論します。

### NLLB のセットアップ

オンラインで Python 3 の仮想環境を作り、CTranslate2 と SentencePiece をインストールします。NLLB を使うシェルごとに、`TRN_PYTHON` に仮想環境の Python 実行ファイルの絶対パスを設定してください。

Linux / macOS（Bash または Zsh）

```sh
python3 -m venv "$HOME/.venvs/trn-nllb"
. "$HOME/.venvs/trn-nllb/bin/activate"
python -m pip install ctranslate2==4.9.1 sentencepiece==0.2.1
export TRN_PYTHON="$HOME/.venvs/trn-nllb/bin/python"
```

Windows（PowerShell）

```powershell
python -m venv "$env:USERPROFILE\.venvs\trn-nllb"
$env:TRN_PYTHON = "$env:USERPROFILE\.venvs\trn-nllb\Scripts\python.exe"
& $env:TRN_PYTHON -m pip install ctranslate2==4.9.1 sentencepiece==0.2.1
```

オンラインのまま `trn model nllb-600m` または `trn model nllb-1.3b` でモデルを準備して選択します。その後は通常どおり翻訳できます。`trn start` は不要です。

## 5. オフラインで使う準備

オンラインのうちに `trn download` で選択中のモデルを準備します。選択を変えずに 12B を準備するには `trn download gemma-12b` を実行します。準備と検証が終わるまで待ってください。NLLB の場合は Python の依存関係も事前に準備します（[NLLB のセットアップ](#nllb-のセットアップ)を参照）。`trn models` で保存先を確認できます。ダウンロードが中断したら同じコマンドを再実行してください。

コンピューターやユーザーを変えた場合、または `XDG_CACHE_HOME` を変更した場合は、キャッシュを準備し直すか、新しい保存先にコピーします。Windows では `XDG_CACHE_HOME` が未設定なら `%LOCALAPPDATA%` が使われます。

## 6. 設定

選択内容は `$XDG_CONFIG_HOME/trn/config.json` に保存されます。未設定の場合は `os.UserConfigDir()`（Linux は通常 `~/.config`、macOS は `~/Library/Application Support`、Windows は `%APPDATA%`）の下の `trn/config.json` を使います。保存済みの設定がない場合に限り、従来の `TRN_MODEL=fast|quality` がそれぞれ `gemma-4b` と `gemma-12b` に対応します。どちらの設定もなければ `gemma-4b` が既定です。モデルキャッシュ配下の Gemma 用ディレクトリは従来どおり `fast/` と `quality/` です。同じ場所に NLLB 用の `nllb-600m/` と `nllb-1.3b/` が作られます。

| 環境変数 | 用途 |
|---|---|
| `XDG_CACHE_HOME` | キャッシュのルートを指定する。その配下の `trn/models/` にモデルを保存する。 |
| `TRN_RUNTIME_DIR` | ダウンロードした llama.cpp ランタイムの保存先を指定する。既定はユーザーのキャッシュ配下。 |
| `TRN_PORT` | ローカルの Gemma サービスのポートを変更する。Gemma での翻訳、`start`、`status`、`stop` で同じ値を使う。 |
| `TRN_MODEL_PATH` | 上級者向け。Gemma は既存の GGUF ファイル、NLLB は必要なモデルファイルが入った既存のディレクトリを指定する。選択したモデルのファイル検証に合格する必要がある。この設定が有効な間は `trn remove` を実行できない。 |
| `TRN_PYTHON` | NLLB 用仮想環境の Python の絶対パス。Linux/macOS では `bin/python`、Windows では `Scripts/python.exe`。 |
| `TRN_LLAMA_SERVER` | インストール済みの llama.cpp サーバーの実行ファイルを使う。 |

## 7. 原文の言語判定

原文の言語を指定しない場合、`trn` は文字の種類から判定します。仮名（半角カタカナを含む）があれば日本語、仮名と漢字がなくラテン文字があれば英語、それ以外は中国語として扱います。`・`、`･`、`ー` などの記号は仮名とはみなさず、翻訳時の入力にはそのまま残します。漢字だけの日本語や複数の言語が混ざる文、重要な文書では `--from zh`、`--from ja`、`--from en` で明示してください。

## 8. トラブルシューティング

- **初回の翻訳に時間がかかる。** 既定のモデルは約 2.49 GB あり、ダウンロード後にメモリへ読み込みます。起動できない場合はネット接続、ディスクの空き容量、ローカルサービスのログを確認してください。
- **ダウンロードに失敗する。** GitHub と Hugging Face への接続を確認して `trn download` を再実行します。組織のプロキシで証明書エラーが出る場合は、組織から提供された信頼済みの CA 証明書を入れ、証明書検証は有効のままにしてください。
- **ポートが使用中、またはローカルサービスが応答しない。** `trn status` を確認し、必要に応じて `trn stop` の後に翻訳をやり直します。`TRN_PORT` を変更した場合は各コマンドで揃えてください。
- **メモリが足りない。** Gemma サービスを停止し、`trn model gemma-4b` で小さいモデルに切り替えます。
- **指定と異なる言語で出力される。** `--from` と `-t` を明示します。`0.3.1-go` では中国語を指定しても英語が返る場合がありました。この不具合は `0.3.2-go` で修正されています。`trn --from ja -t zh "お先に失礼します。"` で確認できます。
- **言語は合っているが、意味が違う。** 原文と照合し、語調、日付、金額、否定、条件が正しく伝わっているか確認してください。

## 9. モデルとライセンス

CLI のソースコードには [MIT ライセンス](../LICENSE) が適用されます。TranslateGemma の重みは別途配布され、[Gemma 利用規約](https://ai.google.dev/gemma/terms)と[禁止用途ポリシー](https://ai.google.dev/gemma/prohibited_use_policy)が適用されます。`trn` は固定されたリビジョンから取得し、SHA-256 を検証します。取得元とチェックサムは [`cmd/trn/main.go`](../cmd/trn/main.go)、ランタイムの一覧は [`cmd/trn/runtime.go`](../cmd/trn/runtime.go) を参照してください。

NLLB の重みには [CC-BY-NC-4.0](https://creativecommons.org/licenses/by-nc/4.0/)（非商用利用のみ）が適用されます。NLLB は下訳に使い、訳文は原文と照合してください。

## 10. 翻訳の実測レポート

`0.3.2-go` のレポートは、3 言語の全 6 方向について、短文から複数段落の文章まで、原文と加工していない出力、各回の処理時間、所見を記録しています。意味が変わった箇所も確認できます。[実測レポートを読む（中国語）](translation-report-0.3.2.md)
