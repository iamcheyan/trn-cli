# trn-cli user guide

[简体中文](guide.zh-CN.md) · **English** · [日本語](guide.ja.md)

`trn` is a command-line tool for translating between Chinese, Japanese and English on your own computer. It ships as a single executable. The default TranslateGemma backend needs no preinstalled Go, Python, llama.cpp or compiler. Its first translation downloads and verifies the runtime and model. Once those are cached, you can translate offline without an API key.

This guide covers v0.3.9, including persistent model selection and NLLB support.

- [Release version file (`VERSION`)](../VERSION)
- [Download the published v0.3.9](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.9)
- [Translation test report (Chinese)](translation-report-0.3.2.md)

## 1. Install

Download the v0.3.9 archive for your operating system and CPU. To build from source with Go 1.24 or later, run `go build -o trn ./cmd/trn` from the repository root. On Windows, use `-o trn.exe`.

| OS | Architecture | Archive |
|---|---|---|
| Linux | x86-64 | `trn-0.3.9-linux-amd64.tar.gz` |
| Linux | ARM64 | `trn-0.3.9-linux-arm64.tar.gz` |
| macOS | Intel | `trn-0.3.9-darwin-amd64.tar.gz` |
| macOS | Apple silicon | `trn-0.3.9-darwin-arm64.tar.gz` |
| Windows | x86-64 | `trn-0.3.9-windows-amd64.zip` |
| Windows | ARM64 | `trn-0.3.9-windows-arm64.zip` |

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

Run a translation while connected to the internet:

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

# Select a model interactively, or select the 12B model directly
trn model
trn model gemma-12b

# List models and cache paths, or show local metadata without downloading
trn models
trn version

# Prepare the selected model or an explicit model without changing the selection
trn download
trn download nllb-600m

# Remove the selected model's cache or the cache for an explicit ID
trn remove
trn remove nllb-600m

# Start the selected Gemma model or an explicit Gemma model
trn start
trn start gemma-4b
trn status
trn stop
```

Running `trn` without arguments prints the full help, including the command list, options and examples. Every subcommand omits a leading dash: `trn model`, `trn download`, `trn start`, `trn update`, `trn settings`. The older `trn -model`, `trn -v` and `trn download -model ID` forms still work, but the documentation uses subcommands.

Without an ID, `trn model` uses the CLI’s standard-input prompt in the terminal: enter the number next to the model you want. The selection is saved only after model preparation succeeds, whether you enter a number or pass an ID. Selecting or downloading a model prepares its files without starting a service. NLLB weights download and verify without the Python dependencies; a missing interpreter is reported when translating. Gemma starts automatically on translation or explicitly via `trn start`. `status` and `stop` manage only the Gemma service; NLLB does not start one.

### Translation options

| Option | Purpose |
|---|---|
| `-t` | Required target language: `zh`, `ja` or `en`. |
| `--from` | Optional source language: `zh`, `ja` or `en`. Set this explicitly for mixed-language input. |
| `--file` | Read text from a UTF-8 file. |
| `--no-kana` | Turn off kana readings for this invocation. |

### Save CLI settings

`trn settings` lists the saved options. Use `trn settings set kana on` or `trn settings set kana off` to control readings. Kana is on by default. Japanese translations include readings after kanji. When translating Japanese into Chinese, the annotated Japanese original goes to stderr and the Chinese translation goes to stdout. Use `--no-kana` to turn readings off for one invocation.

Use `trn settings set target ja` to save a default target. Choose `zh`, `ja`, or `en`, or use `none` to clear it. An explicit `-t` takes precedence.

## 4. Models and hardware

| Model ID | Model | Notes |
|---|---|---|
| `gemma-4b` (default) | TranslateGemma 4B Q4_K_M, about 2.49 GB | Start here for general CPU use. |
| `gemma-12b` | TranslateGemma 12B Q4_K_M, about 7.30 GB | Try it for more complex text. It is slower on the CPU, uses more RAM and can still make errors. |
| `nllb-600m` | NLLB-200 distilled 600M, CTranslate2 INT8, about 0.63 GB | Draft translation. |
| `nllb-1.3b` | NLLB-200 distilled 1.3B, CTranslate2 INT8, about 1.39 GB | Draft translation. |

Allow additional RAM for the inference runtime, the translation context and your operating system. `trn stop` shuts down the Gemma service and releases its memory. Once set up, NLLB runs locally in a new process for each translation without a background service.

### Set up NLLB

While online, create a Python 3 virtual environment and install CTranslate2 and SentencePiece. Keep `TRN_PYTHON` set to the absolute path to the venv interpreter in every shell where you use NLLB.

Linux or macOS (Bash or Zsh):

```sh
python3 -m venv "$HOME/.venvs/trn-nllb"
. "$HOME/.venvs/trn-nllb/bin/activate"
python -m pip install ctranslate2==4.9.1 sentencepiece==0.2.1
export TRN_PYTHON="$HOME/.venvs/trn-nllb/bin/python"
```

Windows (PowerShell):

```powershell
python -m venv "$env:USERPROFILE\.venvs\trn-nllb"
$env:TRN_PYTHON = "$env:USERPROFILE\.venvs\trn-nllb\Scripts\python.exe"
& $env:TRN_PYTHON -m pip install ctranslate2==4.9.1 sentencepiece==0.2.1
```

Run `trn model nllb-600m` (or `trn model nllb-1.3b`) while online to prepare and select it. Then run a translation as usual, without `trn start`.

## 5. Prepare for offline use

While online, run `trn download` for the selected model or `trn download gemma-12b` to prepare 12B without switching. Wait for preparation and verification to finish. For NLLB, the Python dependencies must also be ready before going offline (see [Set up NLLB](#set-up-nllb)). Use `trn models` to see the cache paths. If a download is interrupted, rerun the same command.

After switching computers or user accounts, or changing `XDG_CACHE_HOME`, prepare the cache again or copy the cached files to the corresponding location. Windows uses `%LOCALAPPDATA%` by default unless `XDG_CACHE_HOME` is set.

## 6. Configuration

The model selection is saved to `$XDG_CONFIG_HOME/trn/config.json` when set, otherwise under `os.UserConfigDir()` (`~/.config` on Linux, `~/Library/Application Support` on macOS, `%APPDATA%` on Windows), with `trn/config.json` appended. With no saved config, the legacy `TRN_MODEL=fast|quality` setting maps to `gemma-4b` or `gemma-12b`, respectively. If neither is set, `gemma-4b` is the default. The Gemma cache directories remain `fast/` and `quality/` under the model cache root. NLLB uses `nllb-600m/` and `nllb-1.3b/` under the same root.

| Environment variable | Purpose |
|---|---|
| `XDG_CACHE_HOME` | Set the cache root. Models go under `trn/models/` within it. |
| `TRN_RUNTIME_DIR` | Choose where to store the downloaded llama.cpp runtime. The default is under your user cache directory. |
| `TRN_PORT` | Set the local Gemma inference port. Use the same value for Gemma translation, `start`, `status` and `stop`. |
| `TRN_MODEL_PATH` | Advanced override: point to an existing GGUF file for Gemma or a directory containing the required NLLB files. The files must pass verification for the selected model. `trn remove` is not allowed while this override is set. |
| `TRN_PYTHON` | Absolute path to the NLLB venv interpreter (`bin/python` on Linux/macOS or `Scripts/python.exe` on Windows). |
| `TRN_LLAMA_SERVER` | Use an existing llama.cpp server executable. |

## 7. Source language detection

By default, `trn` uses character-based rules. Kana letters (including half-width katakana) signal Japanese. Otherwise, Latin letters without Han characters signal English, and the remaining input defaults to Chinese. Symbols such as `・`, `･` and `ー` do not count as kana and are preserved in the input. For Japanese written entirely in kanji, mixed-language text or important translations, specify the source with `--from zh`, `--from ja` or `--from en`.

## 8. Troubleshooting

- **The first translation is taking a long time.** The default model requires a download of about 2.49 GB before loading into memory. Check network access, free disk space and the local service log if startup fails.
- **The download failed.** Check access to GitHub and Hugging Face, then retry `trn download`. If a corporate proxy causes certificate errors, install the trusted CA certificate provided by your organization and keep certificate checks enabled.
- **The local service is unresponsive or the port is in use.** Run `trn status`, then try `trn stop` and retry the translation. If you change `TRN_PORT`, use the same value for all commands.
- **The machine is running out of memory.** Stop the Gemma service and switch to `gemma-4b` using `trn model gemma-4b`.
- **The output is in the wrong language.** Set `--from` and `-t` explicitly. The bug that could return English with a Chinese target in `0.3.1-go` was fixed in `0.3.2-go`. Try `trn --from ja -t zh "お先に失礼します。"` to check.
- **The language is right but the meaning is off.** Compare the translation with the source, especially tone, dates, amounts, negation and conditions.

## 9. Models and licenses

The CLI source uses the [MIT License](../LICENSE). TranslateGemma weights are distributed separately under the [Gemma Terms of Use](https://ai.google.dev/gemma/terms) and [Prohibited Use Policy](https://ai.google.dev/gemma/prohibited_use_policy). `trn` downloads the weights from pinned revisions and verifies their SHA-256 hashes. For model sources and checksums, see [`cmd/trn/main.go`](../cmd/trn/main.go) and [`cmd/trn/nllb.go`](../cmd/trn/nllb.go). For the runtime manifest, see [`cmd/trn/runtime.go`](../cmd/trn/runtime.go).

NLLB weights are licensed under [CC-BY-NC-4.0](https://creativecommons.org/licenses/by-nc/4.0/) (noncommercial use only). Use NLLB for drafts and review its output against the source.

## 10. Translation test report

The `0.3.2-go` report records source texts, raw model output, single-run times and review notes. It covers all six language directions, with examples ranging from short sentences to a multi-paragraph text. The notes show where the model changed the meaning. [Read the report (Chinese)](translation-report-0.3.2.md)
