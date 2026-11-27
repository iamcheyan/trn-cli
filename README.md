# trn-cli

`trn` is a local-first command line translator for Chinese, Japanese, and English. It runs on CPU, sends translated text only to a service bound to `127.0.0.1`, and has no API account or recurring fee. The `gemma` install extra enables the default 4B model and the optional 12B model. A base install without that extra can still run `trn --small`.

[中文手册：安装、命令速查、模型选择与 13 条实测](docs/guide.zh-CN.md) · [多模型对照](benchmarks/results.md)

## Install

Requirements: Python 3.11+, a C++ compiler, CMake, and disk space for the model you choose. The default `fast` profile uses TranslateGemma 4B Q4_K_M; `small` uses a 418M parameter CTranslate2 model; `quality` uses TranslateGemma 12B Q4_K_M.

```sh
python -m venv .venv
. .venv/bin/activate
python -m pip install -U pip
python -m pip install '.[gemma]'
```

On Debian/Ubuntu, install build tools first:

```sh
sudo apt install build-essential cmake
```

Windows users need the Visual Studio C++ Build Tools and CMake. macOS users need Xcode Command Line Tools and CMake.

## Use

```sh
trn -t ja "今天工作完成了"                  # inline readings after kanji (default)
trn -t ja --line-kana "今天工作完成了"      # separate reading line
trn -t ja --no-kana "今天工作完成了"        # plain Japanese translation
trn --from ja -t zh "お先に失礼します"
trn -t en --file notes.txt
cat article.txt | trn -t ja
trn --small -t zh "お先に失礼します"       # experimental low-memory drafts
trn --quality -t ja "今天工作完成了"       # optional 12B model
trn start --small
trn status
trn stop                                      # unload the resident model
trn models                                    # show model sizes and cache paths
trn download --quality
trn download --small
trn remove --small
```

The first use downloads the selected model and verifies its SHA-256 before loading it. After that, it can run fully offline. Set `TRN_MODEL_PATH` to use a specific GGUF file or CTranslate2 model directory, `XDG_CACHE_HOME` to move the cache, or `TRN_PORT` to change the local service port. The default cache is `$XDG_CACHE_HOME/trn/models/` or `~/.cache/trn/models/`.

The background process starts automatically on the first translation and stays resident to avoid loading weights on every command. It accepts connections only on the loopback interface. Run `trn stop` to release its memory. It does not start at system boot. The service holds one model at a time; changing profiles unloads the current model before loading the other one.

Source language is detected from kana/Latin characters. Text containing only Han characters is treated as Chinese; use `--from ja` for Japanese text written without kana.

For `-t ja`, parenthesized hiragana follows the corresponding kanji on the same line by default, e.g. `今日（きょう）の仕事（しごと）は終（お）わりました。`. Compounds stay together, and existing kana are not repeated in the reading. Use `--inline-kana` to select this mode explicitly, `--line-kana` for a separate reading line, or `--no-kana` to omit readings. Only the annotations are gray in a color-capable terminal. Pipes and files receive uncolored text; set `NO_COLOR=1` to disable coloring in a terminal. Readings come from a local dictionary, not a second model call; unusual names or ambiguous words may be misread.

## Model profiles

| Flag | Model | Weight download | Measured peak RSS | Use |
|---|---|---:|---:|---|
| default / `--fast` | TranslateGemma 4B Q4_K_M | 2.49 GB | 4.45 GiB | Balanced default; best tested memory/quality tradeoff |
| `--quality` | TranslateGemma 12B Q4_K_M | 7.30 GB | 10.7 GiB | Optional quality tier for systems with memory to spare |
| `--small` | M2M100 418M CTranslate2 INT8 | 0.49 GB | 1.19 GiB max observed | Experimental, visibly less reliable low-memory draft mode |

The 4B CLI translated the 836-character long sample in 128 seconds with four chunks. It kept the overall structure and deadlines but mistranslated “incremental replication” as “incremental backup.” A separate single-call 4B model probe took 112 seconds; these timings use different execution paths. The earlier 12B CLI test took about eight minutes on the same input and used over twice the resident memory. Both sizes can still mishandle an isolated short expression: the 12B model dropped the thanks and produced a broken sentence for “Thank you for taking the time to review the draft.” **The 12B model is opt-in**; it is not selected automatically on 32 GB machines.

The small M2M100 model is much faster and used 0.89 GiB RSS in a single-input run (1.19 GiB for sentence batching), but it mistranslated technical terms and dropped details in the long sample. It also translated “お先に失礼します” as “首先，我对不起,” which changes the meaning. Sentence-level chunking avoided paragraph repetition but did not fix the underlying errors. `--small` is experimental and prints a warning every time; use the default 4B model for normal use.

The NLLB-200 600M and 1.3B INT8 candidates were also measured and rejected as defaults: they used about 1.37 and 2.4 GiB peak RSS, respectively, but repeated or omitted critical details in the long sample. Their weights are not included in this project.

## Model sources and licenses

- TranslateGemma 4B and 12B are downloaded from pinned revisions of [`bullerwins/translategemma-4b-it-GGUF`](https://huggingface.co/bullerwins/translategemma-4b-it-GGUF) and [`bullerwins/translategemma-12b-it-GGUF`](https://huggingface.co/bullerwins/translategemma-12b-it-GGUF). Each weight file is SHA-256 checked. Google Gemma Terms of Use and the Prohibited Use Policy apply; those terms differ from this CLI's MIT license.
- The small model is [`JustFrederik/m2m_100_418m_ct2_int8`](https://huggingface.co/JustFrederik/m2m_100_418m_ct2_int8), pinned to a fixed revision and checked file by file. Its model card declares MIT.

Review each model's license before using it. Model weights are downloaded separately and are never included in GitHub releases or this repository.

## Quality and speed

The [4B CLI report](docs/guide.zh-CN.md#4b-实测报告) shows 13 inputs and raw translations, with per-case timings and an error review. [`benchmarks/results.md`](benchmarks/results.md) compares candidate models. These are practical local checks, not standardized benchmarks. Review important translations before relying on them.

## Privacy

- The runtime server binds to `127.0.0.1`, never a public network interface.
- Text is processed locally and is not sent to a model provider.
- Model download is the only network access required for normal setup.
- Avoid putting private text in shell history; pipe it from a file or standard input instead.
