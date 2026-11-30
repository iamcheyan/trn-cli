# trn-cli

The default branch contains the stable Python CLI. The experimental Go rewrite is developed on the go-rewrite branch (`VERSION` records the current Go release); see [README-go.md](README-go.md) for current features and downloads, plus the [0.3.2 translation report](docs/go-translation-report-0.3.2.md).

Go release archives are available for Linux, macOS, and Windows on amd64 and arm64. Users do not need Python or llama.cpp installed: the Go CLI downloads and verifies its matching CPU inference runtime and selected model on first use. After setup, it translates fully offline. Model weights are not distributed in GitHub releases.

The Go port currently supports TranslateGemma 4B and 12B. The Python branch remains the stable reference while Go translation quality and feature parity are reviewed.
