package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func modelCacheReady(key string) bool {
	path := modelPath(key)
	if model, ok := nllbModels[key]; ok {
		for name, file := range model.files {
			if !modelFilePresent(filepath.Join(path, name), file.size) {
				return false
			}
		}
		return len(model.files) > 0
	}
	model, ok := models[key]
	return ok && modelFilePresent(path, model.size)
}

func modelFilePresent(path string, size int64) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() == size
}

func modelSetupHint(lang string) string {
	for _, key := range modelKeys {
		if modelCacheReady(key) {
			return ""
		}
	}
	return settingsText(lang, "firstModel")
}

func requireModel(key, lang string) error {
	if modelCacheReady(key) {
		return nil
	}
	if hint := modelSetupHint(lang); hint != "" {
		return errors.New(hint)
	}
	return fmt.Errorf("%s: %s", key, settingsText(lang, "selectModel"))
}

func interactiveModelMenu(pick menuPicker) error {
	selected := 0
	for {
		current, err := readSelection(configPath())
		if err != nil {
			return err
		}
		settings, err := readSettings(settingsPath())
		if err != nil {
			return err
		}
		lang := settings.UILanguage
		running := ""
		if state, err := readRuntime(); err == nil && apiHealthy() {
			running = state.Model
		}
		choices := make([]string, 0, len(modelKeys)+1)
		for _, key := range modelKeys {
			status := settingsText(lang, "missing")
			if modelCacheReady(key) {
				status = settingsText(lang, "cached")
				if _, nllb := nllbModels[key]; nllb && checkNLLBRuntime() != nil {
					status = settingsText(lang, "missingPython")
				}
				if key == current {
					status += " · " + settingsText(lang, "active")
				}
			}
			if key == running {
				status += " · " + settingsText(lang, "running")
			}
			choices = append(choices, fmt.Sprintf("%s · %s [%s]", key, modelName(key), status))
		}
		choices = append(choices, settingsText(lang, "exit"))
		title := settingsText(lang, "models")
		if hint := modelSetupHint(lang); hint != "" {
			title += "\r\n" + hint
		}
		index, err := pick(title, lang, choices, selected)
		if err != nil || index < 0 || index == len(modelKeys) {
			return err
		}
		selected = index
		if err := modelActionMenu(pick, modelKeys[index], lang); err != nil {
			return err
		}
	}
}

func modelActionMenu(pick menuPicker, key, lang string) error {
	title := key + " — " + modelName(key)
	ready := modelCacheReady(key)
	actions := []string{"modelDownloadSelect", "modelDownloadOnly"}
	if ready {
		actions = []string{"modelUse", "modelDelete", "modelRedownload"}
	}
	choices := make([]string, 0, len(actions)+1)
	for _, action := range actions {
		choices = append(choices, settingsText(lang, action))
	}
	choices = append(choices, settingsText(lang, "back"))
	choice, err := pick(title, lang, choices, 0)
	if err != nil || choice < 0 || choice == len(actions) {
		return err
	}
	if ready && choice == 1 {
		choice, err := pick(settingsText(lang, "confirmDelete"), lang, []string{settingsText(lang, "back"), settingsText(lang, "modelDelete")}, 0)
		if err != nil || choice != 1 {
			return err
		}
		if err := removeModel(key); err != nil {
			return modelNotice(pick, lang, settingsText(lang, "operationFailed")+err.Error())
		}
		return nil
	}
	prep := prepareModel
	if ready {
		prep = func(key string) error {
			if err := requireModel(key, lang); err != nil {
				return err
			}
			return verifyModel(key)
		}
	}
	if choice == 0 {
		prepare := prep
		prep = func(key string) error {
			if err := prepare(key); err != nil {
				return err
			}
			if _, nllb := nllbModels[key]; nllb {
				return ensureNLLBRuntime(context.Background())
			}
			return nil
		}
		err = switchModel(configPath(), key, prep)
	} else {
		err = prepareModel(key)
	}
	if err != nil {
		return modelNotice(pick, lang, settingsText(lang, "operationFailed")+err.Error())
	}
	return nil
}

func modelNotice(pick menuPicker, lang, message string) error {
	_, err := pick(message, lang, []string{settingsText(lang, "back")}, 0)
	return err
}
