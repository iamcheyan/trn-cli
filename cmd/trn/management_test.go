package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stageNLLBFixture replaces the NLLB artifact list with small local files so
// preparation can be tested without downloading the real weights.
func stageNLLBFixture(t *testing.T, key string) string {
	t.Helper()
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	model, ok := nllbModels[key]
	if !ok {
		t.Fatalf("unknown %s", key)
	}
	t.Cleanup(func() { nllbModels[key] = model })
	fixture := model
	fixture.files = make(map[string]struct {
		size   int64
		sha256 string
	})
	dir := modelPath(key)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for name := range model.files {
		content := []byte(name)
		fixture.files[name] = struct {
			size   int64
			sha256 string
		}{int64(len(content)), fmt.Sprintf("%x", sha256.Sum256(content))}
		if err := os.WriteFile(filepath.Join(dir, name), content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	nllbModels[key] = fixture
	return dir
}

func TestNLLBPreparationDoesNotRequirePython(t *testing.T) {
	dir := stageNLLBFixture(t, "nllb-600m")
	missing := filepath.Join(t.TempDir(), "no-python-here")
	t.Setenv("TRN_PYTHON", missing)

	// Selecting and downloading weights must succeed without the interpreter.
	if err := prepareModel("nllb-600m"); err != nil {
		t.Fatalf("prepareModel blocked by the missing interpreter: %v", err)
	}
	if err := run([]string{"download", "nllb-600m"}); err != nil {
		t.Fatalf("download failed: %v", err)
	}
	if err := run([]string{"model", "nllb-600m"}); err != nil {
		t.Fatalf("model selection failed: %v", err)
	}
	if key, err := readSelection(configPath()); err != nil || key != "nllb-600m" {
		t.Fatalf("selection = %q, %v", key, err)
	}
	for name := range nllbModels["nllb-600m"].files {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Fatalf("missing prepared file %s: %v", name, err)
		}
	}

	// The missing runtime is still reported, but with setup steps.
	hint := modelRuntimeHint("nllb-600m")
	if !strings.Contains(hint, "ctranslate2") || !strings.Contains(hint, "TRN_PYTHON") {
		t.Fatalf("unexpected runtime hint %q", hint)
	}
	err := checkNLLBRuntime()
	if err == nil || !strings.Contains(err.Error(), "python3 -m venv") || !strings.Contains(err.Error(), "TRN_PYTHON") {
		t.Fatalf("unexpected runtime error: %v", err)
	}
}

func TestSubcommandsShareOneNamingStyle(t *testing.T) {
	stageNLLBFixture(t, "nllb-600m")
	t.Setenv("TRN_PYTHON", filepath.Join(t.TempDir(), "no-python-here"))

	for _, args := range [][]string{
		{"model", "nllb-600m"},
		{"download", "nllb-600m"},
		{"models"},
		{"version"},
		{"settings"},
	} {
		if err := run(args); err != nil {
			t.Errorf("run(%q) = %v", args, err)
		}
	}
	// Retired flag spellings keep working but are not the documented surface.
	for _, args := range [][]string{{"-model", "nllb-600m"}, {"--model", "nllb-600m"}, {"-model=nllb-600m"}, {"-v"}} {
		if err := run(args); err != nil {
			t.Errorf("legacy run(%q) = %v", args, err)
		}
	}
	if err := run([]string{"download", "nllb-600m", "gemma-4b"}); err == nil {
		t.Error("download accepted two model IDs")
	}
	if err := run([]string{"download", "nllb-600m", "-model", "gemma-4b"}); err == nil {
		t.Error("download accepted a positional and a flag model ID")
	}
}

func TestBareInvocationPrintsHelp(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	stdout, stderr := captureTranslation(t, nil)
	for _, want := range []string{"用法：", "trn model [ID]", "trn settings", "trn update [--check]", "示例："} {
		if !strings.Contains(stdout, want) {
			t.Errorf("help is missing %q", want)
		}
	}
	if stderr != "" {
		t.Errorf("help wrote to stderr: %q", stderr)
	}
}
