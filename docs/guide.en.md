# trn-cli user guide

[简体中文](guide.zh-CN.md) · **English** · [日本語](guide.ja.md)

`trn` is a command-line tool for translating between Chinese, Japanese and English on your own computer. It ships as a single executable. The default TranslateGemma backend needs no preinstalled Go, Python, llama.cpp or compiler. Use `trn model` to download and verify a model before translating. Once those are cached, you can translate offline without an API key.

This guide covers v0.3.10, including persistent model selection and NLLB support.

- [Release version file (`VERSION`)](../VERSION)
- [Download the published v0.3.10](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.10)
- [Translation test report (Chinese)](translation-report-0.3.2.md)

## 1. Install

Download the v0.3.10 archive for your operating system and CPU. To build from source with Go 1.24 or later, run `go build -o trn ./cmd/trn` from the repository root. On Windows, use `-o trn.exe`.

| OS | Architecture | Archive |
|---|---|---|
| Linux | x86-64 | `trn-0.3.10-linux-amd64.tar.gz` |
| Linux | ARM64 | `trn-0.3.10-linux-arm64.tar.gz` |
| macOS | Intel | `trn-0.3.10-darwin-amd64.tar.gz` |
| macOS | Apple silicon | `trn-0.3.10-darwin-arm64.tar.gz` |
| Windows | x86-64 | `trn-0.3.10-windows-amd64.zip` |
| Windows | ARM64 | `trn-0.3.10-windows-arm64.zip` |

Extract the archive and run `trn` (`trn.exe` on Windows). Put the executable in a directory on your `PATH` to run it from anywhere. The release includes a matching `.SHA256SUMS` file for each archive. Compare its SHA-256 hash with the output of `sha256sum` on Linux, `shasum -a 256` on macOS, or `Get-FileHash -Algorithm SHA256` in PowerShell, passing the archive filename to the command.

The Linux TranslateGemma runtime requires glibc 2.34 or later. Debian 12 and Ubuntu 22.04 meet this requirement.

### Update trn

```sh
trn update --check  # Check for an update without downloading the archive
trn update          # Download and replace the current executable
```

`trn update` checks GitHub Releases for newer versions, including prereleases but excluding drafts and unversioned builds. Releases use `vX.Y.Z` tags starting with `0.3.5`. Compatibility releases let `0.3.3-go` and `0.3.4-go` update directly to the newest version. It selects the archive for your platform and verifies the file size and SHA-256 checksum before replacing the executable. On Linux and macOS, it preserves the regular permission bits and ensures that the owner can execute the file. On Windows, it keeps a backup of the previous `.exe`. After the command exits, you can remove the backup directory shown in the output.

Run the update command while online with write access to the installation directory. You can update without a GitHub login or API key. The command leaves your model cache intact and runs with your current permissions. If the directory is unwritable, update manually using your original installation method or install `trn` in a directory you can write to. Continue to use your package manager if you installed `trn` that way. For `0.3.2-go` or earlier, download and extract the new version manually once.

## 2. First run and model setup

While online, run `trn model`. Use ↑/↓ to pick a model, press Enter, then choose “Download and use.” After preparation, run a translation:

```sh
trn -t ja "今天工作完成了"
```

With the default `gemma-4b`, `trn` downloads the llama.cpp CPU inference runtime for your platform (about 13–25 MB) and the TranslateGemma 4B Q4_K_M model (about 2.49 GB). It verifies the expected sizes and SHA-256 hashes, then starts the local model service and translates your text.

The default model cache is `~/.cache/trn/models/` or `%LOCALAPPDATA%\trn\models\` on Windows. Downloads require access to GitHub and Hugging Face. Later commands reuse the cached files. Starting the service also requires loading the model into memory, which may take tens of seconds on a slower CPU.

Once the cache is ready, you can disconnect and continue translating. With TranslateGemma, your text goes only to the inference service on `127.0.0.1`.

## 3. Common commands

```sh
# Translate text and optionally specify the source language
trn -t ja "今天工作完成了"
trn --from ja -t zh "お先に失礼します。"

# Read a UTF-8 file or pipe text through standard input
trn --from en -t zh --file article.txt
cat article.txt | trn --from zh -t en

# Interactively manage model status, download, selection and deletion
trn model

# Show local program and model information
trn version

# Start the selected Gemma model or an explicit Gemma model
trn start
trn status
trn stop
```

Running `trn` without arguments prints the full help. Model management is centralized in the interactive `trn model` menu, which shows the selected model, running state, cache status and NLLB runtime dependencies. Select a model to download and switch, download without switching, repair the cache or delete it. Use ↑/↓ and Enter for every choice. Downloads are size and SHA-256 verified, and selection is saved only after successful preparation. NLLB weights can be downloaded without Python dependencies; missing dependencies are reported when translating. `trn models`, `trn download` and `trn remove` have been removed. Gemma starts automatically for translation or via `trn start`; `trn status` and `trn stop` manage the service.

### Translation options

| Option | Purpose |
|---|---|
| `-t` | Required target language: `zh`, `ja` or `en`. |
| `--from` | Optional source language: `zh`, `ja` or `en`. Set this explicitly for mixed-language input. |
| `--file` | Read text from a UTF-8 file. |
| `--no-kana` | Turn off kana readings for this invocation. |

### Save CLI settings

Run `trn settings` for the interactive settings menu. It controls kana readings, the default target language and the interface language (Chinese, Japanese or English). The initial interface language is inferred from `LC_ALL`, `LC_MESSAGES` or `LANG`; the chosen language is saved. Kana readings are on by default. Japanese translations include readings, and Japanese-to-Chinese translations print the annotated original to stderr while keeping the Chinese result on stdout. `--no-kana` disables readings for one invocation. The menu can set the default target to `zh`, `ja` or `en`, or clear it; an explicit `-t` takes precedence.

## 4. Models and hardware

| Model ID | Model | Notes |
|---|---|---|
| `gemma-4b` (default) | TranslateGemma 4B Q4_K_M, about 2.49 GB | Start here for general CPU use. |
| `gemma-12b` | TranslateGemma 12B Q4_K_M, about 7.30 GB | Try it for more complex text. It is slower on the CPU, uses more RAM and can still make errors. |
| `nllb-600m` | NLLB-200 distilled 600M, CTranslate2 INT8, about 0.63 GB | Draft translation. |
| `nllb-1.3b` | NLLB-200 distilled 1.3B, CTranslate2 INT8, about 1.39 GB | Draft translation. |

Allow additional RAM for the inference runtime, the translation context and your operating system. `trn stop` shuts down the Gemma service and releases its memory. Once set up, NLLB runs locally in a new process for each translation without a background service.

### Set up NLLB

Run `trn model` while online and select `nllb-600m` or `nllb-1.3b` to download and use it. On first use, trn downloads a standalone Python runtime verified by SHA-256 and installs pinned CTranslate2 and SentencePiece dependencies under your user cache. No system Python installation is needed. Retry the selection if setup is interrupted. Afterward translation works offline without `trn start` or `TRN_PYTHON`. If you explicitly set `TRN_PYTHON`, trn uses your own interpreter and does not modify its packages. The standalone runtime currently supports Linux and macOS x86-64 and ARM64, plus Windows x86-64.

## 5. Prepare for offline use

While online, use the `trn model` menu to prepare and verify a model. Choose “download without switching” to prepare a model in advance. trn automatically prepares NLLB's Python dependencies when you select or use the model (see [Set up NLLB](#set-up-nllb)); downloading only the weights does not install dependencies. The menu shows cache state and can retry interrupted downloads.

After switching computers or user accounts, or changing `XDG_CACHE_HOME`, prepare the cache again or copy the cached files to the corresponding location. Windows uses `%LOCALAPPDATA%` by default unless `XDG_CACHE_HOME` is set.

## 6. Configuration

The model selection is saved to `$XDG_CONFIG_HOME/trn/config.json` when set, otherwise under `os.UserConfigDir()` (`~/.config` on Linux, `~/Library/Application Support` on macOS, `%APPDATA%` on Windows), with `trn/config.json` appended. With no saved config, the legacy `TRN_MODEL=fast|quality` setting maps to `gemma-4b` or `gemma-12b`, respectively. If neither is set, `gemma-4b` is the default. The Gemma cache directories remain `fast/` and `quality/` under the model cache root. NLLB uses `nllb-600m/` and `nllb-1.3b/` under the same root.

| Environment variable | Purpose |
|---|---|
| `XDG_CACHE_HOME` | Set the cache root. Models go under `trn/models/` within it. |
| `TRN_RUNTIME_DIR` | Choose where to store the downloaded llama.cpp runtime. The default is under your user cache directory. |
| `TRN_PORT` | Set the local Gemma inference port. Use the same value for Gemma translation, `start`, `status` and `stop`. |
| `TRN_MODEL_PATH` | Advanced override: point to an existing GGUF file for Gemma or a directory containing the required NLLB files. The files must pass verification for the selected model. The model menu will not delete this override path. |
| `TRN_PYTHON` | Optional: use a Python environment you manage that already has the NLLB dependencies; otherwise trn downloads a standalone runtime. |
| `TRN_LLAMA_SERVER` | Use an existing llama.cpp server executable. |

## 7. Source language detection

By default, `trn` uses character-based rules. Kana letters (including half-width katakana) signal Japanese. Otherwise, Latin letters without Han characters signal English, and the remaining input defaults to Chinese. Symbols such as `・`, `･` and `ー` do not count as kana and are preserved in the input. For Japanese written entirely in kanji, mixed-language text or important translations, specify the source with `--from zh`, `--from ja` or `--from en`.

## 8. Troubleshooting

- **The first translation is taking a long time.** The default model requires a download of about 2.49 GB before loading into memory. Check network access, free disk space and the local service log if startup fails.
- **The download failed.** Check access to GitHub and Hugging Face, then retry the download or repair the cache in `trn model`. If a corporate proxy causes certificate errors, install the trusted CA certificate provided by your organization and keep certificate checks enabled.
- **The local service is unresponsive or the port is in use.** Run `trn status`, then try `trn stop` and retry the translation. If you change `TRN_PORT`, use the same value for all commands.
- **The machine is running out of memory.** Stop the Gemma service and switch to `gemma-4b` from the `trn model` menu.
- **The output is in the wrong language.** Set `--from` and `-t` explicitly. The bug that could return English with a Chinese target in `0.3.1-go` was fixed in `0.3.2-go`. Try `trn --from ja -t zh "お先に失礼します。"` to check.
- **The language is right but the meaning is off.** Compare the translation with the source, especially tone, dates, amounts, negation and conditions.

## 9. Models and licenses

The CLI source uses the [MIT License](../LICENSE). TranslateGemma weights are distributed separately under the [Gemma Terms of Use](https://ai.google.dev/gemma/terms) and [Prohibited Use Policy](https://ai.google.dev/gemma/prohibited_use_policy). `trn` downloads the weights from pinned revisions and verifies their SHA-256 hashes. For model sources and checksums, see [`cmd/trn/main.go`](../cmd/trn/main.go) and [`cmd/trn/nllb.go`](../cmd/trn/nllb.go). For the runtime manifest, see [`cmd/trn/runtime.go`](../cmd/trn/runtime.go).

NLLB weights are licensed under [CC-BY-NC-4.0](https://creativecommons.org/licenses/by-nc/4.0/) (noncommercial use only). Use NLLB for drafts and review its output against the source.

## 10. Translation test report

The `0.3.2-go` report records source texts, raw model output, single-run times and review notes. It covers all six language directions, with examples ranging from short sentences to a multi-paragraph text. The notes show where the model changed the meaning. [Read the report (Chinese)](translation-report-0.3.2.md)

## Automatic mode

In the development build, `trn -t auto "请确认，ready? また明日！"` detects Chinese, Japanese and English passages and keeps their order in each output. A single language is translated into the other two. For ambiguous Han characters the English output labels both source interpretations. Choose Automatic as the default target in `trn settings`, or use `--from ja` to specify the source of the entire input.

[Mixed-input test results](auto-examples.md)
