package main

import (
	"context"
	_ "embed"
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
		return fmt.Errorf("unknown NLLB model %q", key)
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	for name, f := range m.files {
		url := fmt.Sprintf("https://huggingface.co/%s/resolve/%s/%s", m.repo, m.revision, name)
		if err := downloadVerified(url, filepath.Join(dir, name), f.size, f.sha256); err != nil {
			return fmt.Errorf("prepare NLLB %s: %w", name, err)
		}
	}
	return nil
}

// validateNLLB checks local artifacts without preparing or changing the cache.
func validateNLLB(ctx context.Context, key, dir string, model nllbModel) error {
	for name, file := range model.files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if !fileMatches(filepath.Join(dir, name), file.size, file.sha256) {
			return fmt.Errorf("模型 %s 的本地文件 %s 缺失或未通过校验，请先运行 trn download", key, name)
		}
	}
	return ctx.Err()
}

func nllbRuntimeDir() string {
	return filepath.Join(filepath.Dir(cacheRoot()), "runtime", "nllb-venv")
}

func managedNLLBPython() string {
	if runtime.GOOS == "windows" {
		return filepath.Join(nllbRuntimeDir(), "Scripts", "python.exe")
	}
	return filepath.Join(nllbRuntimeDir(), "bin", "python")
}

func nllbPython() string {
	if python := os.Getenv("TRN_PYTHON"); python != "" {
		return python
	}
	return managedNLLBPython()
}

// ensureNLLBRuntime prepares a private environment once, serialized across
// concurrent CLI and API processes. Explicit interpreters are never modified.
func ensureNLLBRuntime(ctx context.Context) error {
	if err := checkNLLBRuntimeContext(ctx); err == nil {
		return nil
	}
	if os.Getenv("TRN_PYTHON") != "" {
		return checkNLLBRuntimeContext(ctx)
	}
	root := nllbRuntimeDir()
	unlock, err := lockCache(root)
	if err != nil {
		return err
	}
	defer unlock()
	if err := checkNLLBRuntimeContext(ctx); err == nil {
		return nil
	}
	python := "python3"
	if runtime.GOOS == "windows" {
		python = "python"
	}
	if _, err := exec.LookPath(python); err != nil {
		return fmt.Errorf("自动准备 NLLB 需要 Python 3（含 venv）：%w", err)
	}
	fmt.Fprintln(os.Stderr, "首次使用 NLLB：正在创建独立 Python 环境并安装推理依赖……")
	if out, err := exec.CommandContext(ctx, python, "-m", "venv", root).CombinedOutput(); err != nil {
		return fmt.Errorf("创建 NLLB Python 环境失败：%w: %s", err, lastOutputLine(out))
	}
	if out, err := exec.CommandContext(ctx, managedNLLBPython(), "-m", "pip", "install", "ctranslate2==4.9.1", "sentencepiece==0.2.1").CombinedOutput(); err != nil {
		return fmt.Errorf("安装 NLLB 推理依赖失败：%w: %s", err, lastOutputLine(out))
	}
	return checkNLLBRuntimeContext(ctx)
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
	return checkNLLBRuntimeContext(context.Background())
}

func checkNLLBRuntimeContext(ctx context.Context) error {
	cmd := exec.CommandContext(ctx, nllbPython(), "-c", "import ctranslate2, sentencepiece")
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("NLLB 推理环境不可用（可安装 Python 3 后重试；如设置了 TRN_PYTHON，请检查该解释器中的 ctranslate2==4.9.1 和 sentencepiece==0.2.1）：%w: %s", err, lastOutputLine(out))
	}
	return nil
}

//go:embed nllb_translate.py
var nllbScript string

func translateNLLB(key, dir, text, source, target string) (string, error) {
	return translateNLLBContext(context.Background(), key, dir, text, source, target)
}

// translateNLLBContext uses a model directory already verified by the caller.
func translateNLLBContext(ctx context.Context, key, dir, text, source, target string) (string, error) {
	model, ok := nllbModels[key]
	if !ok {
		return "", fmt.Errorf("unknown NLLB model %q", key)
	}
	languages := map[string]string{"zh": "zho_Hans", "ja": "jpn_Jpan", "en": "eng_Latn"}
	src, sok := languages[source]
	dst, dok := languages[target]
	if !sok || !dok {
		return "", fmt.Errorf("NLLB requires source and target languages from zh, ja, en")
	}
	cmd := exec.CommandContext(ctx, nllbPython(), "-c", nllbScript, dir, src, dst, fmt.Sprint(min(runtime.NumCPU(), 8)))
	cmd.Stdin = strings.NewReader(text)
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if exit, ok := err.(*exec.ExitError); ok && len(exit.Stderr) > 0 {
			return "", fmt.Errorf("NLLB %s translation failed: %w: %s", model.name, err, strings.TrimSpace(string(exit.Stderr)))
		}
		return "", fmt.Errorf("NLLB %s translation failed: %w", model.name, err)
	}
	if len(strings.TrimSpace(string(out))) == 0 {
		return "", fmt.Errorf("NLLB %s returned an empty translation", model.name)
	}
	return string(out), nil
}
