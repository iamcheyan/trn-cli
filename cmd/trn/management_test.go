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

func testPicker(keys string, output *strings.Builder) menuPicker {
	input := bufio.NewReader(strings.NewReader(keys))
	return func(title, lang string, choices []string, selected int) (int, error) {
		return pickMenu(input, output, title, lang, choices, selected)
	}
}

const down = "\x1b[B"
const up = "\x1b[A"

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
	if err := interactiveModelMenu(testPicker(down+down+"\r\r\rq", &menu)); err != nil {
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

	for _, args := range [][]string{{"model", "nllb-600m"}, {"start", "gemma-4b"}, {"download"}, {"download", "nllb-600m"}, {"models"}, {"remove"}, {"-model", "nllb-600m"}, {"--model", "nllb-600m"}, {"-v"}} {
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
	if err := interactiveModelMenu(testPicker(down+down+"\r\r\rq", &output)); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(output.String(), "已下载（缺 Python 依赖）") || !strings.Contains(output.String(), "设为当前模型") || !strings.Contains(output.String(), "当前选用") {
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
	if err := interactiveModelMenu(testPicker(down+down+"\rqq", &output)); err != nil {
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
	t.Setenv("LC_ALL", "en_US.UTF-8")
	keys := "\r" + down + "\r" + up + up + "\r" + down + "\r" + up + "\rq"
	if err := settingsMenu(testPicker(keys, &output), settingsPath()); err != nil {
		t.Fatal(err)
	}
	got, err := readSettings(settingsPath())
	if err != nil {
		t.Fatal(err)
	}
	if got.Kana || got.Target != "ja" || got.UILanguage != "ja" {
		t.Fatalf("settings = %+v", got)
	}
	if !strings.Contains(output.String(), "trn 設定") || !strings.Contains(output.String(), "オフ") {
		t.Fatalf("expected Japanese menu and save messages: %s", output.String())
	}
}

func TestBareInvocationPrintsHelp(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TRN_MODEL_PATH", "")
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	stdout, stderr := captureTranslation(t, nil)
	for _, want := range []string{"用法：", "trn model", "trn settings", "trn update [--check]", "示例：", "还没有下载模型"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("help is missing %q", want)
		}
	}
	if !strings.HasPrefix(stdout, "还没有下载模型。请运行 trn model") {
		t.Error("download instructions should appear before the help")
	}
	if stderr != "" {
		t.Errorf("help wrote to stderr: %q", stderr)
	}
}

func TestCLIStartupAndStatusFollowSavedLanguage(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TRN_MODEL_PATH", "")
	t.Setenv("LC_ALL", "en_US.UTF-8")
	for _, sample := range []struct{ lang, hint, help, status string }{
		{"zh", "还没有下载模型", "用法：", "本地翻译服务未运行"},
		{"ja", "モデルがありません", "使い方：", "ローカル翻訳サービスは停止しています"},
		{"en", "No model is downloaded", "Usage:", "The local translation service is not running"},
	} {
		t.Run(sample.lang, func(t *testing.T) {
			if err := setCLISetting(settingsPath(), "ui-language", sample.lang); err != nil {
				t.Fatal(err)
			}
			out, stderr := captureTranslation(t, nil)
			if !strings.HasPrefix(out, sample.hint) || !strings.Contains(out, sample.help) || stderr != "" {
				t.Fatalf("unexpected startup output: %q, %q", out, stderr)
			}
			out, stderr = captureTranslation(t, []string{"status"})
			if strings.TrimSpace(out) != sample.status || stderr != "" {
				t.Fatalf("unexpected status output: %q, %q", out, stderr)
			}
		})
	}
}

func TestBareInvocationWithCachedModelSkipsDownloadHint(t *testing.T) {
	t.Setenv("TRN_MODEL_PATH", "")
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	stageNLLBFixture(t, "nllb-600m")
	stdout, stderr := captureTranslation(t, nil)
	if !strings.Contains(stdout, "用法：") || strings.Contains(stdout, "还没有下载模型") || stderr != "" {
		t.Fatalf("expected only help when a model is cached, got stdout=%q stderr=%q", stdout, stderr)
	}
}
