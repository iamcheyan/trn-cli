package main

import (
	"bufio"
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
	var menu strings.Builder
	if err := interactiveModelMenu(bufio.NewReader(strings.NewReader("3\n1\nq\n")), &menu); err != nil {
		t.Fatalf("interactive model selection failed: %v", err)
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

func TestRemovedModelCommandsAndNewModelMenu(t *testing.T) {
	stageNLLBFixture(t, "nllb-600m")
	t.Setenv("TRN_PYTHON", filepath.Join(t.TempDir(), "no-python-here"))

	if err := run([]string{"model", "nllb-600m"}); err != nil {
		t.Fatalf("direct model selection = %v", err)
	}
	for _, args := range [][]string{{"download"}, {"download", "nllb-600m"}, {"models"}, {"remove"}, {"-model", "nllb-600m"}, {"--model", "nllb-600m"}, {"-v"}} {
		if err := run(args); err == nil {
			t.Errorf("removed command run(%q) succeeded", args)
		}
	}
	if err := run([]string{"version"}); err != nil {
		t.Errorf("version = %v", err)
	}
	if err := run([]string{"settings", "set", "kana", "off"}); err == nil {
		t.Error("legacy settings subcommands should be removed")
	}
}

func TestInteractiveModelMenuShowsStateAndOffersActions(t *testing.T) {
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	dir := stageNLLBFixture(t, "nllb-600m")
	t.Setenv("TRN_PYTHON", filepath.Join(t.TempDir(), "no-python-here"))
	var output strings.Builder
	input := bufio.NewReader(strings.NewReader("3\n1\nq\n"))
	if err := interactiveModelMenu(input, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "已下载（缺 Python 依赖）") || !strings.Contains(output.String(), "设为当前模型") {
		t.Fatalf("model UI did not show state/actions: %s", output.String())
	}
	if key, err := readSelection(configPath()); err != nil || key != "nllb-600m" {
		t.Fatalf("selected model = %q, %v", key, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "model.bin")); err != nil {
		t.Fatalf("model cache changed during selection: %v", err)
	}
}

func TestInteractiveModelMenuShowsNotDownloadedActions(t *testing.T) {
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	dir := stageNLLBFixture(t, "nllb-600m")
	for name := range nllbModels["nllb-600m"].files {
		if err := os.Remove(filepath.Join(dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	var output strings.Builder
	input := bufio.NewReader(strings.NewReader("3\n0\nq\n"))
	if err := interactiveModelMenu(input, &output); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "[未下载]") || !strings.Contains(output.String(), "下载并设为当前模型") {
		t.Fatalf("model UI did not offer download for a missing model: %s", output.String())
	}
}

func TestSystemUILanguageUsesLocaleEnvironment(t *testing.T) {
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_MESSAGES", "")
	t.Setenv("LANG", "ja_JP.UTF-8")
	if got := systemUILanguage(); got != "ja" {
		t.Fatalf("system language = %q, want ja", got)
	}
	t.Setenv("LANG", "zh-Hant_TW.UTF-8")
	if got := systemUILanguage(); got != "zh" {
		t.Fatalf("system language = %q, want zh", got)
	}
}

func TestRemovingSelectedModelFallsBackToGemma(t *testing.T) {
	dir := stageNLLBFixture(t, "nllb-600m")
	if err := writeSelection(configPath(), "nllb-600m"); err != nil {
		t.Fatal(err)
	}
	if err := removeModel("nllb-600m"); err != nil {
		t.Fatal(err)
	}
	if key, err := readSelection(configPath()); err != nil || key != "gemma-4b" {
		t.Fatalf("selection after remove = %q, %v", key, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "model.bin")); !os.IsNotExist(err) {
		t.Fatalf("model file remains: %v", err)
	}
}

func TestInteractiveSettingsPersistsTogglesAndUILanguage(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	var output strings.Builder
	input := bufio.NewReader(strings.NewReader("1\n3\n2\n2\n2\n0\n"))
	if err := settingsMenu(input, &output, settingsPath()); err != nil {
		t.Fatal(err)
	}
	got, err := readSettings(settingsPath())
	if err != nil {
		t.Fatal(err)
	}
	if got.Kana || got.Target != "ja" || got.UILanguage != "ja" {
		t.Fatalf("settings = %+v", got)
	}
	if !strings.Contains(output.String(), "trn 設定") || !strings.Contains(output.String(), "設定を保存しました") {
		t.Fatalf("expected Japanese menu and save messages: %s", output.String())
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
