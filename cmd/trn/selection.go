package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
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
			return "", uiError("trn 配置中的模型无效。请运行 trn model 重新选择", "trn の設定に無効なモデルが指定されています。trn model で選び直してください", "The configured model is invalid. Run trn model to choose again")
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
		return unknownModel(key)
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
		return unknownModel(key)
	}
	if err := prepare(key); err != nil {
		return err
	}
	return writeSelection(path, key)
}
func unknownModel(key string) error {
	return uiError("未知模型 %q", "不明なモデル %q", "Unknown model %q", key)
}

func validModel(key string) bool {
	key = canonicalModel(key)
	_, gemma := models[key]
	_, nllb := nllbModels[key]
	return gemma || nllb
}

var modelKeys = []string{"gemma-4b", "gemma-12b", "nllb-600m", "nllb-1.3b"}
