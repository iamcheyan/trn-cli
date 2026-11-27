# trn-cli

`trn` is a local-first command line translator for Chinese, Japanese, and English. It downloads one quantized model the first time, then translates without an API account or recurring fee. The model runs on your CPU through `llama.cpp`; translated text is sent only to a service bound to `127.0.0.1` on your own computer.

## Install

Requirements: Python 3.11+, a C++ compiler, CMake, and enough free disk space for the selected model. `llama-cpp-python` builds its CPU backend during installation when a matching wheel is unavailable.

```sh
python -m venv .venv
. .venv/bin/activate
python -m pip install -U pip
python -m pip install .
```

On Debian/Ubuntu, install build tools first:

```sh
sudo apt install build-essential cmake
```

Windows users need the Visual Studio C++ Build Tools and CMake. macOS users need Xcode Command Line Tools and CMake.

## Use

```sh
trn -t ja "今天工作完成了"
trn --from ja -t zh "お先に失礼します"
trn -t en --file notes.txt
cat article.txt | trn -t ja
trn --fast -t ja "今天工作完成了"  # smaller 4B model
trn --quality -t ja "今天工作完成了" # higher-quality 12B model
trn start          # select a model by RAM, download it if needed, and keep it in memory
trn status
trn stop           # unload the model
trn models         # show both model sizes and cache paths
trn download       # download the quality model without starting inference
trn download --fast
trn remove         # stop the server and remove the quality model
```

The first use downloads the selected model and verifies its SHA-256 before loading it. After that, the app can run fully offline. Set `TRN_MODEL_PATH` to use a specific model file, `XDG_CACHE_HOME` to move the cache, or `TRN_PORT` to change the local service port. The default cache is `$XDG_CACHE_HOME/trn/models/` or `~/.cache/trn/models/`.

The background process starts automatically on the first translation and stays resident to avoid loading the weights on every command. It accepts connections only on the loopback interface. Run `trn stop` when you want to release its memory. It does not start at system boot. The service holds one selected model in memory; changing between `--fast` and `--quality` unloads the previous one and loads the requested model.

By default, `trn` selects the 12B quality profile when the computer has at least 24 GB of physical RAM; otherwise it selects 4B to avoid pushing a smaller machine into swap. Override this with `--quality`, `--fast`, or the `TRN_MODEL=quality|fast` environment variable.

Source language is detected from kana/Latin characters. Text containing only Han characters is treated as Chinese; use `--from ja` for Japanese text written without kana.

## Model choice

The quality model is **TranslateGemma 12B Q4_K_M**: about 7.30 GB on disk and roughly 11 GB resident memory in our CPU probe. A 32 GB machine is a better fit. On the test host with 16 GB RAM, it loaded but caused additional swap use and left limited headroom, so automatic selection uses 4B there.

Use `--fast` for **TranslateGemma 4B Q4_K_M**, about 2.49 GB on disk. It uses less memory and answered short prompts in roughly 3–8 seconds after startup on the test host, but it made more punctuation and omission errors in the reviewed samples. 12B took about 19–32 seconds for the tested short prompts on the same CPU, with better phrasing in the cases compared.

Both models are downloaded from pinned revisions of [`bullerwins/translategemma-12b-it-GGUF`](https://huggingface.co/bullerwins/translategemma-12b-it-GGUF) and [`bullerwins/translategemma-4b-it-GGUF`](https://huggingface.co/bullerwins/translategemma-4b-it-GGUF). The 12B SHA-256 is `9196d728812afbf5efc10b539298585725edc3a4ecc092c22fdde5bbaf41879e`; the 4B SHA-256 is `7f7357c14abd9da4eb200b38b05da502cd6e10d7e1d403fbc9f78c19f3209b72`.

Model weights are governed by Google's [Gemma Terms of Use](https://ai.google.dev/gemma/terms) and [Prohibited Use Policy](https://ai.google.dev/gemma/prohibited_use_policy); these differ from this CLI's MIT license. Review the model terms before use. The app downloads weights directly from Hugging Face on first use; it does not upload prompts or translations.

## Quality and speed

[`benchmarks/results.md`](benchmarks/results.md) records the local comparisons, test prompts, and long-text result. The tests are a small practical review, not a standardized benchmark or a claim of human-level accuracy. Translation quality varies by subject and direction; review important text before relying on it.

## Privacy

- The runtime server binds to `127.0.0.1`, never a public network interface.
- Text is processed locally and is not sent to a model provider.
- The model download is the only network access required for normal setup.
- Avoid putting private text in shell history; pipe it from a file or standard input instead.
