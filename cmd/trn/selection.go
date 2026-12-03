package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type selectionConfig struct {
	Model string `json:"model"`
}

func configPath() string {
	if p := os.Getenv("XDG_CONFIG_HOME"); p != "" {
		return filepath.Join(p, "trn", "config.json")
	}
	if runtime.GOOS == "windows" && os.Getenv("APPDATA") != "" {
		return filepath.Join(os.Getenv("APPDATA"), "trn", "config.json")
	}
	if p, err := os.UserConfigDir(); err == nil {
		return filepath.Join(p, "trn", "config.json")
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".config", "trn", "config.json")
}

func canonicalModel(key string) string {
	switch key {
	case "fast":
		return "gemma-4b"
	case "quality":
		return "gemma-12b"
	default:
		return key
	}
}
func readSelection(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err == nil {
		var cfg selectionConfig
		if json.Unmarshal(data, &cfg) != nil || !validModel(cfg.Model) {
			return "", errors.New("trn 配置中的模型无效；请用 trn -model ID 重新选择")
		}
		return canonicalModel(cfg.Model), nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if legacy := os.Getenv("TRN_MODEL"); legacy != "" && validModel(canonicalModel(legacy)) {
		return canonicalModel(legacy), nil
	}
	return "gemma-4b", nil
}
func writeSelection(path, key string) error {
	if !validModel(key) {
		return fmt.Errorf("未知模型 %q", key)
	}
	return writeConfig(path, selectionConfig{Model: key})
}

func writeConfig(path string, config any) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(config)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".config-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, writeErr := tmp.Write(append(data, '\n'))
	syncErr := tmp.Sync()
	closeErr := tmp.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
func switchModel(path, key string, prepare func(string) error) error {
	key = canonicalModel(key)
	if !validModel(key) {
		return fmt.Errorf("未知模型 %q", key)
	}
	if err := prepare(key); err != nil {
		return err
	}
	return writeSelection(path, key)
}
func validModel(key string) bool {
	key = canonicalModel(key)
	_, gemma := models[key]
	_, nllb := nllbModels[key]
	return gemma || nllb
}

var modelKeys = []string{"gemma-4b", "gemma-12b", "nllb-600m", "nllb-1.3b"}

func pickModel(input io.Reader, current string) (string, error) {
	fmt.Fprintf(os.Stderr, "当前模型：%s\n", current)
	for i, key := range modelKeys {
		fmt.Fprintf(os.Stderr, "  %d. %s — %s\n", i+1, key, modelName(key))
	}
	fmt.Fprint(os.Stderr, "选择模型：")
	value, err := bufio.NewReader(input).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	value = strings.TrimSpace(value)
	for i, key := range modelKeys {
		if value == fmt.Sprint(i+1) || value == key {
			return key, nil
		}
	}
	return "", errors.New("无效模型选择")
}
