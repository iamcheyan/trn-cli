package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func modelFiles(key string) map[string]struct {
	size   int64
	sha256 string
} {
	if model, ok := nllbModels[key]; ok {
		return model.files
	}
	model, ok := models[key]
	if !ok {
		return nil
	}
	return map[string]struct {
		size   int64
		sha256 string
	}{model.file: {size: model.size, sha256: model.hash}}
}

func modelCacheReady(key string) bool {
	root := modelPath(key)
	if _, nllb := nllbModels[key]; !nllb {
		root = filepath.Dir(root)
	}
	files := modelFiles(key)
	if len(files) == 0 {
		return false
	}
	for name, expected := range files {
		info, err := os.Stat(filepath.Join(root, name))
		if err != nil || info.Size() != expected.size {
			return false
		}
	}
	return true
}

func modelRunning(key string) bool {
	state, err := readRuntime()
	return err == nil && state.Model == key && apiHealthy()
}

func modelStatus(key, lang string) string {
	if modelRunning(key) {
		return settingsText(lang, "running")
	}
	if !modelCacheReady(key) {
		return settingsText(lang, "missing")
	}
	if _, nllb := nllbModels[key]; nllb && checkNLLBRuntime() != nil {
		return settingsText(lang, "missingPython")
	}
	return settingsText(lang, "cached")
}

func interactiveModelMenu(input *bufio.Reader, output io.Writer) error {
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
		fmt.Fprintf(output, "\n%s\n%s%s\n", settingsText(lang, "models"), settingsText(lang, "current"), current)
		for i, key := range modelKeys {
			marker := " "
			if key == current {
				marker = "*"
			}
			fmt.Fprintf(output, "%s %d. %-12s %-36s [%s]\n", marker, i+1, key, modelName(key), modelStatus(key, lang))
		}
		fmt.Fprint(output, settingsText(lang, "chooseModel"))
		line, err := input.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		choice := strings.TrimSpace(line)
		if choice == "q" || choice == "Q" || (choice == "" && errors.Is(err, io.EOF)) {
			return nil
		}
		index, parseErr := strconv.Atoi(choice)
		if parseErr != nil || index < 1 || index > len(modelKeys) {
			fmt.Fprintln(output, settingsText(lang, "modelInvalid"))
			if errors.Is(err, io.EOF) {
				return nil
			}
			continue
		}
		if err := modelActionMenu(input, output, modelKeys[index-1]); err != nil {
			return err
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
	}
}

func modelActionMenu(input *bufio.Reader, output io.Writer, key string) error {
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
		ready := modelCacheReady(key)
		fmt.Fprintf(output, "\n%s — %s\n%s%s\n%s%s\n", key, modelName(key),
			settingsText(lang, "modelDetail"), current, settingsText(lang, "state"), modelStatus(key, lang))
		if ready {
			fmt.Fprintf(output, "1. %s\n2. %s\n3. %s\n0. %s\n%s", settingsText(lang, "modelUse"),
				settingsText(lang, "modelRedownload"), settingsText(lang, "modelDelete"), settingsText(lang, "back"), settingsText(lang, "select"))
		} else {
			fmt.Fprintf(output, "1. %s\n2. %s\n0. %s\n%s", settingsText(lang, "modelDownloadSelect"),
				settingsText(lang, "modelDownloadOnly"), settingsText(lang, "back"), settingsText(lang, "select"))
		}
		line, readErr := input.ReadString('\n')
		if readErr != nil && !errors.Is(readErr, io.EOF) {
			return readErr
		}
		switch strings.TrimSpace(line) {
		case "0", "q", "Q":
			return nil
		case "1":
			err = switchModel(configPath(), key, prepareModel)
			if err != nil {
				fmt.Fprintf(output, "%s%v\n", settingsText(lang, "operationFailed"), err)
			} else {
				fmt.Fprintf(output, "%s%s\n", settingsText(lang, "selected"), key)
				if hint := modelRuntimeHint(key); hint != "" {
					fmt.Fprintln(output, hint)
				}
			}
		case "2":
			if ready {
				if !confirmAction(input, output, settingsText(lang, "confirmRedownload")) {
					continue
				}
				if err = removeModel(key); err == nil {
					err = switchModel(configPath(), key, prepareModel)
				}
			} else {
				err = prepareModel(key)
			}
			if err != nil {
				fmt.Fprintf(output, "%s%v\n", settingsText(lang, "operationFailed"), err)
			} else {
				fmt.Fprintf(output, "%s%s\n", settingsText(lang, "prepared"), key)
				if hint := modelRuntimeHint(key); hint != "" {
					fmt.Fprintln(output, hint)
				}
			}
		case "3":
			if !ready {
				fmt.Fprintln(output, settingsText(lang, "modelInvalid"))
				continue
			}
			if !confirmAction(input, output, settingsText(lang, "confirmDelete")) {
				continue
			}
			if err := removeModel(key); err != nil {
				fmt.Fprintf(output, "%s%v\n", settingsText(lang, "deleteFailed"), err)
			} else {
				fmt.Fprintln(output, settingsText(lang, "deleted"))
			}
		default:
			fmt.Fprintln(output, settingsText(lang, "modelInvalid"))
		}
		if errors.Is(readErr, io.EOF) {
			return nil
		}
	}
}

func confirmAction(input *bufio.Reader, output io.Writer, prompt string) bool {
	fmt.Fprint(output, prompt)
	line, err := input.ReadString('\n')
	return err == nil && (strings.EqualFold(strings.TrimSpace(line), "y") || strings.EqualFold(strings.TrimSpace(line), "yes"))
}
