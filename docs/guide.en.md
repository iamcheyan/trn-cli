# trn-cli user guide

[简体中文](guide.zh-CN.md) · **English** · [日本語](guide.ja.md)

`trn` is a command-line tool for translating between Chinese, Japanese and English on your own computer. It ships as a single executable. You can run it without installing Go, Python, llama.cpp or a compiler, and it needs no API key. The first translation downloads and verifies the runtime and model. Once those are cached, you can translate offline.

- [Current version (`VERSION`)](../VERSION)
- [Download v0.3.5](https://github.com/iamcheyan/trn-cli/releases/tag/v0.3.5)
- [Translation test report (Chinese)](translation-report-0.3.2.md)

## 1. Install

On the release page, pick the archive that matches your operating system and CPU:

| OS | Architecture | Archive |
|---|---|---|
| Linux | x86-64 | `trn-0.3.5-linux-amd64.tar.gz` |
| Linux | ARM64 | `trn-0.3.5-linux-arm64.tar.gz` |
| macOS | Intel | `trn-0.3.5-darwin-amd64.tar.gz` |
| macOS | Apple silicon | `trn-0.3.5-darwin-arm64.tar.gz` |
| Windows | x86-64 | `trn-0.3.5-windows-amd64.zip` |
| Windows | ARM64 | `trn-0.3.5-windows-arm64.zip` |

Extract the archive and run `trn` (`trn.exe` on Windows). Put the executable in a directory on your `PATH` to run it from anywhere. The release includes a matching `.SHA256SUMS` file for each archive. Compare its SHA-256 hash with the output of `sha256sum` on Linux, `shasum -a 256` on macOS, or `Get-FileHash -Algorithm SHA256` in PowerShell, passing the archive filename to the command.

Linux binaries require glibc 2.34 or later. Debian 12 and Ubuntu 22.04 meet this requirement.

### Update trn

```sh
trn update --check  # Check for an update without downloading the archive
trn update          # Download and replace the current executable
```

`trn update` checks GitHub Releases for newer versions, including prereleases but excluding drafts and unversioned builds. Releases use `vX.Y.Z` tags starting with `0.3.5`. A one-time compatibility release lets `0.3.3-go` and `0.3.4-go` update automatically. It selects the archive for your platform and verifies the file size and SHA-256 checksum before replacing the executable. On Linux and macOS, it preserves the regular permission bits and ensures that the owner can execute the file. On Windows, it keeps a backup of the previous `.exe`. After the command exits, you can remove the backup directory shown in the output.

Run the update command while online with write access to the installation directory. You can update without a GitHub login or API key. The command leaves your model cache intact and runs with your current permissions. If the directory is unwritable, update manually using your original installation method or install `trn` in a directory you can write to. Continue to use your package manager if you installed `trn` that way. For `0.3.2-go` or earlier, download and extract the new version manually once.

## 2. First run and model setup

Run a translation while connected to the internet:

```sh
trn -t ja "今天工作完成了"
```

`trn` downloads the llama.cpp CPU inference runtime for your platform (about 13–25 MB) and the default TranslateGemma 4B Q4_K_M model (about 2.49 GB). It verifies the expected sizes and SHA-256 hashes, then starts the local model service and translates your text.

The default model cache is `~/.cache/trn/models/` or `%LOCALAPPDATA%\trn\models\` on Windows. Downloads require access to GitHub and Hugging Face. Later commands reuse the cached files. Starting the service also requires loading the model into memory, which may take tens of seconds on a slower CPU.

Once the cache is ready, you can disconnect and continue translating. Your text goes only to the inference service on `127.0.0.1`.

## 3. Common commands

```sh
# Translate text and optionally specify the source language
trn -t ja "今天工作完成了"
trn --from ja -t zh "お先に失礼します。"

# Read a UTF-8 file or pipe text through standard input
trn --from en -t zh --file article.txt
cat article.txt | trn --from zh -t en

# Use the 12B model
trn --quality -t ja --file letter.txt

# Prepare either model ahead of time
trn download
trn download --quality

# See model cache paths, check the service and free its memory
trn models
trn status
trn stop

# Remove the cached 4B or 12B file, respectively
trn remove
trn remove --quality

# Show the CLI version
trn version
```

### Translation options

| Option | Purpose |
|---|---|
| `-t` | Required target language: `zh`, `ja` or `en`. |
| `--from` | Optional source language: `zh`, `ja` or `en`. Set this explicitly for mixed-language input. |
| `--file` | Read text from a UTF-8 file. |
| `--fast` | Use TranslateGemma 4B Q4_K_M, the default model. |
| `--quality` | Use TranslateGemma 12B Q4_K_M. |
| `--no-kana` | Omit kana readings in Japanese output. |

Japanese output includes kana readings after kanji by default. Supported terminals display readings in gray. Use `--no-kana` for plain output.

## 4. Models and hardware

| Profile | Model download size | Notes |
|---|---|---|
| Default (`--fast`) | TranslateGemma 4B Q4_K_M, about 2.49 GB | Start here for general CPU use. |
| `--quality` | TranslateGemma 12B Q4_K_M, about 7.30 GB | Try it for more complex text. It is slower on the CPU, uses more RAM and can still make errors. |

Allow additional RAM for the inference runtime, the translation context and your operating system. `trn stop` shuts down the model service and releases its memory.

## 5. Prepare for offline use

Run `trn download` while online for the default model. If you intend to use 12B, also run `trn download --quality`. Wait for the command to report that the runtime is ready and the model passed verification. Use `trn models` to see the expected cache paths. If a download is interrupted, rerun the same command. Files must pass verification before use.

After switching computers or user accounts, or changing `XDG_CACHE_HOME`, prepare the cache again or copy the cached files to the corresponding location. Windows uses `%LOCALAPPDATA%` by default unless `XDG_CACHE_HOME` is set.

## 6. Configuration

| Environment variable | Purpose |
|---|---|
| `XDG_CACHE_HOME` | Set the cache root. Models go under `trn/models/` within it. |
| `TRN_RUNTIME_DIR` | Choose where to store the downloaded llama.cpp runtime. The default is under your user cache directory. |
| `TRN_PORT` | Set the local inference port. Use the same value for translation and the `start`, `status` and `stop` commands. |
| `TRN_MODEL_PATH` | Override the model file path. Provide a model that matches the selected profile and keep unrelated files out of this path. |
| `TRN_LLAMA_SERVER` | Use an existing llama.cpp server executable. |

## 7. Source language detection

By default, `trn` uses character-based rules. Kana letters (including half-width katakana) signal Japanese. Otherwise, Latin letters without Han characters signal English, and the remaining input defaults to Chinese. Symbols such as `・`, `･` and `ー` do not count as kana and are preserved in the input. For Japanese written entirely in kanji, mixed-language text or important translations, specify the source with `--from zh`, `--from ja` or `--from en`.

## 8. Troubleshooting

- **The first translation is taking a long time.** The default model requires a download of about 2.49 GB before loading into memory. Check network access, free disk space and the local service log if startup fails.
- **The download failed.** Check access to GitHub and Hugging Face, then retry `trn download`. If a corporate proxy causes certificate errors, install the trusted CA certificate provided by your organization and keep certificate checks enabled.
- **The local service is unresponsive or the port is in use.** Run `trn status`, then try `trn stop` and retry the translation. If you change `TRN_PORT`, use the same value for all commands.
- **The machine is running out of memory.** Stop the service and use the default 4B profile instead of `--quality`.
- **The output is in the wrong language.** Set `--from` and `-t` explicitly. The bug that could return English with a Chinese target in `0.3.1-go` was fixed in `0.3.2-go`. Try `trn --from ja -t zh "お先に失礼します。"` to check.
- **The language is right but the meaning is off.** Compare the translation with the source, especially tone, dates, amounts, negation and conditions.

## 9. Models and licenses

The CLI source uses the [MIT License](../LICENSE). TranslateGemma weights are distributed separately under the [Gemma Terms of Use](https://ai.google.dev/gemma/terms) and [Prohibited Use Policy](https://ai.google.dev/gemma/prohibited_use_policy). `trn` downloads the weights from pinned revisions and verifies their SHA-256 hashes. For the model sources and checksums, see [`cmd/trn/main.go`](../cmd/trn/main.go). For the runtime manifest, see [`cmd/trn/runtime.go`](../cmd/trn/runtime.go).

## 10. Translation test report

The `0.3.2-go` report records source texts, raw model output, single-run times and review notes. It covers all six language directions, with examples ranging from short sentences to a multi-paragraph text. The notes show where the model changed the meaning. [Read the report (Chinese)](translation-report-0.3.2.md)
