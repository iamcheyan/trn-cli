# trn-cli Go rewrite (experimental)

Current Go version: **0.3.2-go** (`VERSION`; printed by `trn version`). Each release updates this value, which GitHub embeds in every platform binary. See the [0.3.2 Chinese/English/Japanese translation report](docs/go-translation-report-0.3.2.md), including the target-language bug fix and 13 tested samples.

Download the archive for your operating system and CPU architecture from the latest Go prerelease: https://github.com/iamcheyan/trn-cli/releases. Extract it and run the included trn binary. No Python, llama.cpp, compiler, package manager, or API key needs to be installed.

The first translation automatically downloads and verifies a CPU inference runtime (about 13–25 MB) and the selected model from pinned sources. The default fast model is TranslateGemma 4B Q4_K_M (2.49 GB); --quality selects the 12B model (7.30 GB). Once both are cached, translation runs offline. The runtime and model are stored in the user cache directory; weights are never uploaded to GitHub.

    trn -t ja "今天工作完成了"
    trn --quality -t en --file article.txt
    cat article.txt | trn -t ja
    trn models
    trn status
    trn stop

The Kagome Japanese dictionary is embedded in the executable for inline kana readings. Set TRN_MODEL_PATH to override the model file, XDG_CACHE_HOME to move the cache, or TRN_PORT to change the local service port. Source detection treats kana as Japanese, Latin without Han as English, and otherwise Chinese.

Supported release targets are Linux, macOS, and Windows on amd64 and arm64. Linux builds currently require glibc 2.34 or newer (for example, Debian 12 or Ubuntu 22.04). The optional TRN_LLAMA_SERVER override remains available for users who already have a llama.cpp server. The experimental Go version does not yet include the Python version's M2M100 small profile; review translation quality before replacing the stable Python CLI.
