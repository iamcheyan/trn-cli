# trn-cli

The default branch contains the stable Python CLI. The experimental Go port is developed on the `go-rewrite` branch; see [README-go.md](README-go.md) for its current features, requirements, and downloadable Linux builds.

The Go executable automatically downloads and verifies TranslateGemma weights, uses an embedded Kagome dictionary for Japanese kana readings, and sends inference only to a loopback `llama-server`. Install llama.cpp separately. Models are not distributed in GitHub releases.

The Go port currently supports TranslateGemma 4B and 12B. The Python branch remains the stable reference while Go translation quality and feature parity are reviewed.
