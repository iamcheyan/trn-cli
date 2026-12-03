package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func modelName(key string) string {
	if m, ok := nllbModels[key]; ok {
		return m.name
	}
	return models[key].name
}

func modelCacheDir(key string) string {
	switch key {
	case "gemma-4b":
		key = "fast"
	case "gemma-12b":
		key = "quality"
	}
	return filepath.Join(cacheRoot(), key)
}

func modelPath(key string) string {
	if p := os.Getenv("TRN_MODEL_PATH"); p != "" {
		return p
	}
	return filepath.Join(modelCacheDir(key), models[key].file)
}

func ensureModel(key string) (string, error) {
	path, err := filepath.Abs(modelPath(key))
	if err != nil {
		return "", err
	}
	override := os.Getenv("TRN_MODEL_PATH") != ""
	if !override {
		unlock, err := lockCache(modelCacheDir(key))
		if err != nil {
			return "", err
		}
		defer unlock()
	}
	if m, ok := nllbModels[key]; ok {
		if override {
			for name, file := range m.files {
				if !fileMatches(filepath.Join(path, name), file.size, file.sha256) {
					return "", uiError("TRN_MODEL_PATH 中的 %s 未通过校验", "TRN_MODEL_PATH 内の %s の検証に失敗しました", "%s in TRN_MODEL_PATH failed verification", name)
				}
			}
			return path, nil
		}
		return path, ensureNLLB(key, path)
	}
	m, ok := models[key]
	if !ok {
		return "", unknownModel(key)
	}
	if override {
		if !fileMatches(path, m.size, m.hash) {
			return "", uiError("TRN_MODEL_PATH 文件未通过校验", "TRN_MODEL_PATH のファイルの検証に失敗しました", "The TRN_MODEL_PATH file failed verification")
		}
		return path, nil
	}
	url := fmt.Sprintf("https://huggingface.co/%s/resolve/%s/%s?download=true", m.repo, m.revision, m.file)
	return path, downloadVerified(url, path, m.size, m.hash)
}

func verifyModel(key string) error {
	path := modelPath(key)
	if model, ok := nllbModels[key]; ok {
		for name, file := range model.files {
			if !fileMatches(filepath.Join(path, name), file.size, file.sha256) {
				return uiError("%s：%s 未通过校验", "%s：%s の検証に失敗しました", "%s: %s failed verification", key, name)
			}
		}
		return nil
	}
	model, ok := models[key]
	if !ok || !fileMatches(path, model.size, model.hash) {
		return uiError("%s：模型文件未通过校验", "%s：モデルファイルの検証に失敗しました", "%s: model file failed verification", key)
	}
	return nil
}

// prepareModel downloads and verifies model files. NLLB's Python dependencies
// are checked when translating, so a missing interpreter does not block a
// download that may take a long time to complete.
func prepareModel(key string) error {
	if _, ok := nllbModels[key]; !ok {
		if _, err := ensureRuntime(); err != nil {
			return err
		}
	}
	_, err := ensureModel(key)
	return err
}

// modelRuntimeHint reports a non-fatal reminder after NLLB is prepared.
func modelRuntimeHint(key string) string {
	if _, ok := nllbModels[key]; !ok {
		return ""
	}
	if err := checkNLLBRuntime(); err == nil {
		return ""
	}
	return uiText(
		"NLLB 模型已就绪。翻译还需要 ctranslate2==4.9.1、sentencepiece==0.2.1 和 TRN_PYTHON。请参阅使用指南。",
		"NLLB モデルの準備ができました。翻訳には ctranslate2==4.9.1、sentencepiece==0.2.1 と TRN_PYTHON の設定が必要です。利用ガイドを参照してください。",
		"The NLLB model is ready. Translation requires ctranslate2==4.9.1, sentencepiece==0.2.1 and TRN_PYTHON. See the user guide.")
}

func runModelSelection(args []string) error {
	if len(args) != 0 {
		return uiError("用法：trn model（用方向键选择模型和操作）", "使い方：trn model（矢印キーでモデルと操作を選択）", "Usage: trn model (use arrow keys to choose a model and action)")
	}
	return terminalMenu("model", func(pick menuPicker) error {
		return interactiveModelMenu(pick)
	})
}

func runManagement(command string, args []string) error {
	if command == "start" {
		if len(args) != 0 {
			return uiError("用法：trn start。请通过 trn model 切换模型", "使い方：trn start。モデルの切り替えは trn model で行います", "Usage: trn start. Use trn model to switch models")
		}
		key, err := readSelection(configPath())
		if err != nil {
			return err
		}
		return startServer(key)
	}
	if len(args) != 0 {
		return uiError("trn %s 不接受参数", "trn %s に引数は指定できません", "trn %s takes no arguments", command)
	}
	switch command {
	case "version":
		return printInfo()
	case "status":
		state, err := readRuntime()
		if err != nil || !apiHealthy() {
			fmt.Println(uiText("本地翻译服务未运行", "ローカル翻訳サービスは停止しています", "The local translation service is not running"))
			return nil
		}
		fmt.Printf(uiText("本地翻译服务正在运行：http://%s\n模型：%s\n", "ローカル翻訳サービスは稼働中です：http://%s\nモデル：%s\n", "Local translation service is running: http://%s\nModel: %s\n"), net.JoinHostPort(state.Host, strconv.Itoa(state.Port)), state.Model)
		if state.LlamaPort != 0 {
			fmt.Printf(uiText("推理端口（内部）：%d\n", "推論用ポート（内部）：%d\n", "Inference port (internal): %d\n"), state.LlamaPort)
		}
	case "stop":
		return stopServer()
	}
	return nil
}

func printInfo() error {
	path, err := os.Executable()
	if err != nil {
		return err
	}
	key, err := readSelection(configPath())
	if err != nil {
		return err
	}
	backend := "llama.cpp " + llamaVersion
	if _, ok := nllbModels[key]; ok {
		backend = "CTranslate2 CPU INT8"
	}
	fmt.Printf(uiText("trn %s (%s/%s)\n程序路径：%q\n当前模型：%s (%s)\n推理后端：%s\n", "trn %s (%s/%s)\n実行ファイル：%q\n選択中のモデル：%s (%s)\n推論バックエンド：%s\n", "trn %s (%s/%s)\nExecutable: %q\nSelected model: %s (%s)\nInference backend: %s\n"), version, runtime.GOOS, runtime.GOARCH, path, key, modelName(key), backend)
	return nil
}

func serverModel() string {
	b, _ := os.ReadFile(filepath.Join(cacheRoot(), "server.profile"))
	return canonicalModel(strings.TrimSpace(string(b)))
}

func removeModel(key string) error {
	if os.Getenv("TRN_MODEL_PATH") != "" {
		return uiError("设置 TRN_MODEL_PATH 时不能删除模型", "TRN_MODEL_PATH が設定されている場合はモデルを削除できません", "Models cannot be deleted while TRN_MODEL_PATH is set")
	}
	unlock, err := lockCache(modelCacheDir(key))
	if err != nil {
		return err
	}
	defer unlock()
	if state, err := readRuntime(); err == nil && state.Model == key && apiHealthy() {
		if err := stopServer(); err != nil {
			return err
		}
	}
	path := modelPath(key)
	if m, ok := nllbModels[key]; ok {
		// Delete only the known artifacts, not any unrelated files in the directory.
		for name := range m.files {
			if err := removeModelFile(filepath.Join(path, name)); err != nil {
				return err
			}
		}
	} else if err := removeModelFile(path); err != nil {
		return err
	}
	if selected, err := readSelection(configPath()); err == nil && selected == key {
		fallback := "gemma-4b"
		for _, candidate := range modelKeys {
			if candidate != key && modelCacheReady(candidate) {
				fallback = candidate
				break
			}
		}
		if err := writeSelection(configPath(), fallback); err != nil {
			return err
		}
		fmt.Printf(uiText("当前模型已改为：%s\n", "選択中のモデルを変更しました：%s\n", "Selected model changed to: %s\n"), fallback)
	}
	fmt.Printf(uiText("已清理模型缓存：%s\n", "モデルキャッシュを削除しました：%s\n", "Model cache deleted: %s\n"), key)
	return nil
}

func removeModelFile(path string) error {
	for _, name := range []string{path, path + ".part"} {
		if err := os.Remove(name); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}
