package main

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// NLLB artifacts are pinned to immutable Hugging Face commits. Every file
// is verified locally against its size and SHA-256.
type nllbModel struct {
	name, repo, revision string
	files                map[string]struct {
		size   int64
		sha256 string
	}
}

var nllbModels = map[string]nllbModel{
	"nllb-600m": {"NLLB-200 distilled 600M INT8", "JustFrederik/nllb-200-distilled-600M-ct2-int8", "302d78f00e6fdb50a1064059df7c392b735e9d05", nllbFiles(622595991, "ed1beaf75134de7505315a5223162f56acff397eff6b50638a500d3936fe707b")},
	"nllb-1.3b": {"NLLB-200 distilled 1.3B INT8", "JustFrederik/nllb-200-distilled-1.3B-ct2-int8", "30c36268408177b0fce2bfcfa205d877accd327d", nllbFiles(1381827087, "72d7533dc7a0e8f10f19a650d4e90faf9cbfa899db5411ad124bd5802bd91263")},
}

func nllbFiles(modelSize int64, modelHash string) map[string]struct {
	size   int64
	sha256 string
} {
	return map[string]struct {
		size   int64
		sha256 string
	}{
		"config.json":             {159, "0c2f6fa2057c7264d052fb4a62ba3476eeae70487acddfa8e779a53a00cbf44c"},
		"model.bin":               {modelSize, modelHash},
		"sentencepiece.bpe.model": {4852054, "14bb8dfb35c0ffdea7bc01e56cea38b9e3d5efcdcb9c251d6b40538e1aab555a"},
		"shared_vocabulary.txt":   {2568098, "a132a83330f45514c2476eb81d1d69b3c41762264d16ce0a7ea982e5d6c728e5"},
	}
}

func ensureNLLB(key, dir string) error {
	m, ok := nllbModels[key]
	if !ok {
		return uiError("未知的 NLLB 模型 %q", "不明な NLLB モデル %q", "unknown NLLB model %q", key)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	for name, f := range m.files {
		url := fmt.Sprintf("https://huggingface.co/%s/resolve/%s/%s", m.repo, m.revision, name)
		if err := downloadVerified(url, filepath.Join(dir, name), f.size, f.sha256); err != nil {
			return uiError("准备 NLLB 文件 %s 失败：%w", "NLLB ファイル %s の準備に失敗しました：%w",
				"Failed to prepare NLLB file %s: %w", name, err)
		}
	}
	return nil
}

// validateNLLB checks local artifacts without preparing or changing the cache.
// Its diagnostic is part of the HTTP response and is independent of the CLI language.
func validateNLLB(ctx context.Context, key, dir string, model nllbModel) error {
	for name, file := range model.files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !fileMatches(filepath.Join(dir, name), file.size, file.sha256) {
			return fmt.Errorf("模型 %s 的本地文件 %s 缺失或未通过校验，请先通过 trn model 下载或修复模型", key, name)
		}
	}
	return ctx.Err()
}

func nllbPython() string {
	if python := os.Getenv("TRN_PYTHON"); python != "" {
		return python
	}
	if runtime.GOOS == "windows" {
		return "python"
	}
	return "python3"
}

// lastOutputLine keeps the useful part of a Python traceback in error messages.
func lastOutputLine(out []byte) string {
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		if line := strings.TrimSpace(lines[i]); line != "" {
			return line
		}
	}
	return ""
}

func checkNLLBRuntime() error {
	return checkNLLBRuntimeContext(context.Background(), currentUILanguage())
}

func checkNLLBRuntimeContext(ctx context.Context, lang string) error {
	cmd := exec.CommandContext(ctx, nllbPython(), "-c", "import ctranslate2, sentencepiece")
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		const setup = "python3 -m venv ~/.local/share/trn/nllb-venv && ~/.local/share/trn/nllb-venv/bin/pip install ctranslate2==4.9.1 sentencepiece==0.2.1"
		return fmt.Errorf(localText(lang,
			"NLLB 翻译需要 Python 环境中的 ctranslate2==4.9.1 和 sentencepiece==0.2.1。\n先建立环境：%s\n再用 TRN_PYTHON 指向该环境的解释器（Windows 为 Scripts\\python.exe）。\n%w: %s",
			"NLLB で翻訳するには、Python 環境に ctranslate2==4.9.1 と sentencepiece==0.2.1 が必要です。\nまず環境を作成してください：%s\n次に TRN_PYTHON にその環境の Python 実行ファイルを指定してください（Windows では Scripts\\python.exe）。\n%w: %s",
			"NLLB translation requires ctranslate2==4.9.1 and sentencepiece==0.2.1 in a Python environment.\nCreate the environment: %s\nThen set TRN_PYTHON to that environment's Python interpreter (Scripts\\python.exe on Windows).\n%w: %s"),
			setup, err, lastOutputLine(out))
	}
	return nil
}

//go:embed nllb_translate.py
var nllbScript string

func translateNLLB(key, dir, text, source, target string) (string, error) {
	return translateNLLBContext(context.Background(), key, dir, text, source, target, currentUILanguage())
}

// translateNLLBContext uses a model directory already verified by the caller.
func translateNLLBContext(ctx context.Context, key, dir, text, source, target, lang string) (string, error) {
	model, ok := nllbModels[key]
	if !ok {
		return "", fmt.Errorf(localText(lang, "未知的 NLLB 模型 %q", "不明な NLLB モデル %q", "unknown NLLB model %q"), key)
	}
	languages := map[string]string{"zh": "zho_Hans", "ja": "jpn_Jpan", "en": "eng_Latn"}
	src, sok := languages[source]
	dst, dok := languages[target]
	if !sok || !dok {
		return "", errors.New(localText(lang,
			"NLLB 的源语言和目标语言必须为 zh、ja 或 en",
			"NLLB の翻訳元と翻訳先の言語は zh、ja、en のいずれかを指定してください",
			"NLLB requires source and target languages from zh, ja, en"))
	}
	cmd := exec.CommandContext(ctx, nllbPython(), "-c", nllbScript, dir, src, dst, fmt.Sprint(min(runtime.NumCPU(), 8)))
	cmd.Stdin = strings.NewReader(text)
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
			return "", fmt.Errorf(localText(lang,
				"NLLB %s 翻译失败：%w：%s", "NLLB %s での翻訳に失敗しました：%w：%s", "NLLB %s translation failed: %w: %s"),
				model.name, err, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf(localText(lang,
			"NLLB %s 翻译失败：%w", "NLLB %s での翻訳に失敗しました：%w", "NLLB %s translation failed: %w"), model.name, err)
	}
	if len(strings.TrimSpace(string(out))) == 0 {
		return "", fmt.Errorf(localText(lang,
			"NLLB %s 返回了空译文", "NLLB %s から空の翻訳結果が返されました", "NLLB %s returned an empty translation"), model.name)
	}
	return string(out), nil
}
