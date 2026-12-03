package main

import (
	"errors"
	"flag"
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
					return "", fmt.Errorf("TRN_MODEL_PATH 中的 %s 未通过校验", name)
				}
			}
			return path, nil
		}
		return path, ensureNLLB(key, path)
	}
	m, ok := models[key]
	if !ok {
		return "", fmt.Errorf("未知模型 %q", key)
	}
	if override {
		if !fileMatches(path, m.size, m.hash) {
			return "", errors.New("TRN_MODEL_PATH 文件未通过校验")
		}
		return path, nil
	}
	url := fmt.Sprintf("https://huggingface.co/%s/resolve/%s/%s?download=true", m.repo, m.revision, m.file)
	return path, downloadVerified(url, path, m.size, m.hash)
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
	return "提示：NLLB 模型已就绪，但翻译还需要 ctranslate2==4.9.1、sentencepiece==0.2.1 和 TRN_PYTHON；详见 trn 使用说明。"
}

func runModelSelection(args []string) error {
	if len(args) > 1 || (len(args) == 1 && !validModel(args[0])) {
		return errors.New("用法：trn model [ID]；运行 trn models 查看模型列表")
	}
	path := configPath()
	var key string
	if len(args) == 0 {
		st, err := os.Stdin.Stat()
		if err != nil || st.Mode()&os.ModeCharDevice == 0 {
			return errors.New("非交互环境请使用 trn model ID")
		}
		current, err := readSelection(path)
		if err != nil {
			return err
		}
		key, err = pickModel(os.Stdin, current)
		if err != nil {
			return err
		}
	} else {
		key = canonicalModel(args[0])
	}
	if err := switchModel(path, key, prepareModel); err != nil {
		return err
	}
	fmt.Printf("当前模型：%s (%s)\n", key, modelName(key))
	if hint := modelRuntimeHint(key); hint != "" {
		fmt.Fprintln(os.Stderr, hint)
	}
	return nil
}

func runManagement(command string, args []string) error {
	switch command {
	case "download", "remove", "start":
		fs := flag.NewFlagSet(command, flag.ContinueOnError)
		id := fs.String("model", "", "模型 ID；默认使用当前模型")
		if err := fs.Parse(args); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return nil
			}
			return err
		}
		if fs.NArg() > 1 {
			return fmt.Errorf("用法：trn %s [ID]", command)
		}
		positional := ""
		if fs.NArg() == 1 {
			positional = fs.Arg(0)
		}
		if positional != "" && *id != "" {
			return fmt.Errorf("用法：trn %s [ID]", command)
		}
		if positional != "" {
			*id = positional
		}
		key := canonicalModel(*id)
		if *id == "" {
			var err error
			key, err = readSelection(configPath())
			if err != nil {
				return err
			}
		}
		if !validModel(key) {
			return errors.New("无效模型 ID；请运行 trn models")
		}
		switch command {
		case "download":
			if err := prepareModel(key); err != nil {
				return err
			}
			if _, ok := nllbModels[key]; ok {
				fmt.Printf("NLLB 模型已校验：%q\n", modelPath(key))
			} else {
				fmt.Printf("推理运行时已就绪，模型已校验：%q\n", modelPath(key))
			}
			if hint := modelRuntimeHint(key); hint != "" {
				fmt.Fprintln(os.Stderr, hint)
			}
			return nil
		case "remove":
			return removeModel(key)
		case "start":
			return startServer(key)
		}
	}
	if len(args) != 0 {
		return fmt.Errorf("trn %s 不接受参数", command)
	}
	switch command {
	case "-v", "version", "--version":
		return printInfo()
	case "models":
		for _, key := range modelKeys {
			fmt.Printf("%s: %s (%q)\n", key, modelName(key), modelPath(key))
		}
	case "status":
		state, err := readRuntime()
		if err != nil || !apiHealthy() {
			fmt.Println("本地翻译服务未运行")
			return nil
		}
		fmt.Printf("本地翻译服务正在运行：http://%s\n模型：%s\n", net.JoinHostPort(state.Host, strconv.Itoa(state.Port)), state.Model)
		if state.LlamaPort != 0 {
			fmt.Printf("推理端口（内部）：%d\n", state.LlamaPort)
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
	fmt.Printf("trn %s (%s/%s)\n程序路径：%q\n当前模型：%s (%s)\n推理后端：%s\n", version, runtime.GOOS, runtime.GOARCH, path, key, modelName(key), backend)
	return nil
}

func serverModel() string {
	b, _ := os.ReadFile(filepath.Join(cacheRoot(), "server.profile"))
	return canonicalModel(strings.TrimSpace(string(b)))
}

func removeModel(key string) error {
	if os.Getenv("TRN_MODEL_PATH") != "" {
		return errors.New("设置 TRN_MODEL_PATH 时不能删除模型")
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
	fmt.Printf("已清理模型缓存：%s\n", key)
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
