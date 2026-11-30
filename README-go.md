# trn-cli Go rewrite (experimental)

This branch builds a Go executable for Linux amd64 and arm64. On first use it downloads the selected TranslateGemma GGUF and verifies its expected size and SHA-256. The Kagome Japanese dictionary is embedded in the executable for inline kana readings.

Inference runs offline through llama-server on 127.0.0.1. Install llama.cpp separately and put llama-server on PATH, or set TRN_LLAMA_SERVER. The Go release does not include the C++ inference runtime or model weights.

    trn -t ja "今天工作完成了"
    trn --quality -t en --file article.txt
    cat article.txt | trn -t ja
    trn download
    trn models
    trn status
    trn stop

The default fast profile uses TranslateGemma 4B Q4_K_M; quality selects 12B Q4_K_M. Input auto-detection treats kana as Japanese, Latin without Han as English, and otherwise Chinese. Long paragraphs are split at sentence or punctuation boundaries. Use --no-kana to suppress readings. Set TRN_MODEL_PATH to override the model file; XDG_CACHE_HOME changes the cache root; TRN_PORT changes the local server port.

This branch is experimental: Python's M2M100 small profile is not ported. Translation-quality parity still needs review before replacing the stable Python CLI. Each branch commit builds and publishes a commit-scoped Linux prerelease. No model files are uploaded to GitHub.
