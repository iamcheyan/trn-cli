package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/gofrs/flock"
)

type cliSettings struct {
	Kana   bool   `json:"kana"`
	Target string `json:"target,omitempty"`
}

func settingsPath() string {
	return filepath.Join(filepath.Dir(configPath()), "settings.json")
}

func readSettings(path string) (cliSettings, error) {
	settings := cliSettings{Kana: true}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return settings, nil
	}
	if err != nil {
		return settings, err
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		return settings, fmt.Errorf("读取 CLI 设置失败：%w", err)
	}
	if settings.Target != "" && !validLang(settings.Target) {
		return settings, errors.New("CLI 设置中的默认目标语言必须为 zh、ja 或 en")
	}
	return settings, nil
}

const settingsUsage = "用法：trn settings [list]\n      trn settings set kana on|off\n      trn settings set target zh|ja|en|none"

func runSettings(args []string) error {
	path := settingsPath()
	switch {
	case len(args) == 0 || (len(args) == 1 && args[0] == "list"):
		settings, err := readSettings(path)
		if err != nil {
			return err
		}
		kana := "off"
		if settings.Kana {
			kana = "on"
		}
		target := settings.Target
		if target == "" {
			target = "none"
		}
		fmt.Printf("kana   %s\ntarget %s\n", kana, target)
		return nil
	case len(args) == 1 && (args[0] == "--help" || args[0] == "-h"):
		fmt.Println(settingsUsage)
		return nil
	case len(args) == 3 && args[0] == "set":
		return setCLISetting(path, args[1], args[2])
	default:
		return errors.New(settingsUsage)
	}
}

func setCLISetting(path, name, value string) error {
	switch name {
	case "kana":
		if value != "on" && value != "off" {
			return errors.New("kana 只接受 on 或 off")
		}
	case "target":
		if value != "none" && !validLang(value) {
			return errors.New("target 只接受 zh、ja、en 或 none")
		}
	default:
		return fmt.Errorf("未知 CLI 设置 %q", name)
	}

	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	lock := flock.New(path + ".lock")
	if err := lock.Lock(); err != nil {
		return err
	}
	defer lock.Unlock()

	settings, err := readSettings(path)
	if err != nil {
		return err
	}
	switch name {
	case "kana":
		settings.Kana = value == "on"
	case "target":
		settings.Target = value
		if value == "none" {
			settings.Target = ""
		}
	}
	if err := writeConfig(path, settings); err != nil {
		return err
	}
	fmt.Printf("%s = %s\n", name, value)
	return nil
}
