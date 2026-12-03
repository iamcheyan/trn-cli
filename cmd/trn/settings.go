package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gofrs/flock"
)

type cliSettings struct {
	Kana       bool   `json:"kana"`
	Target     string `json:"target,omitempty"`
	UILanguage string `json:"uiLanguage,omitempty"`
}

func settingsPath() string {
	return filepath.Join(filepath.Dir(configPath()), "settings.json")
}

func readSettings(path string) (cliSettings, error) {
	settings := cliSettings{Kana: true, UILanguage: systemUILanguage()}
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
	if settings.UILanguage != "zh" && settings.UILanguage != "ja" && settings.UILanguage != "en" {
		settings.UILanguage = systemUILanguage()
	}
	return settings, nil
}

func systemUILanguage() string {
	for _, name := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if language := languageCode(os.Getenv(name)); language != "" {
			return language
		}
	}
	if language := languageCode(platformUILanguage()); language != "" {
		return language
	}
	return "en"
}

func languageCode(locale string) string {
	value := strings.ToLower(strings.TrimSpace(locale))
	parts := strings.FieldsFunc(value, func(r rune) bool { return r == '_' || r == '-' || r == '.' || r == '@' })
	if len(parts) == 0 {
		return ""
	}
	switch parts[0] {
	case "zh":
		return "zh"
	case "ja":
		return "ja"
	case "en":
		return "en"
	default:
		return ""
	}
}

func settingsText(lang, key string) string {
	messages := map[string]map[string]string{
		"zh": {
			"title": "trn 设置", "kana": "日语假名注音", "on": "开", "off": "关",
			"target": "默认目标语言", "none": "未设置", "language": "界面语言",
			"back": "返回", "prompt": "请选择，回车确认：", "invalid": "无效选择，请重试。",
			"saved": "设置已保存。", "zh": "中文", "ja": "日本語", "en": "English",
			"models": "模型管理", "current": "当前模型：", "running": "运行中", "missing": "未下载",
			"cached": "已下载（使用前校验）", "missingPython": "已下载（缺 Python 依赖）",
			"chooseModel": "选择模型编号，q 退出：", "modelUse": "设为当前模型（验证文件）",
			"modelDownloadSelect": "下载并设为当前模型", "modelDownloadOnly": "仅下载，不切换",
			"modelRedownload": "重新下载", "modelDelete": "删除模型", "confirmRedownload": "删除当前缓存并重新下载？[y/N] ",
			"confirmDelete": "确定删除此模型缓存？[y/N] ", "operationFailed": "操作失败：", "deleteFailed": "删除失败：",
			"selected": "当前模型：", "prepared": "模型已准备：", "deleted": "模型缓存已删除。", "modelInvalid": "无效选择，请重试。", "modelDetail": "当前：", "state": "状态：", "select": "选择：",
		},
		"ja": {
			"title": "trn 設定", "kana": "日本語の読み仮名", "on": "オン", "off": "オフ",
			"target": "既定の翻訳先", "none": "未設定", "language": "表示言語",
			"back": "戻る", "prompt": "番号を選んで Enter：", "invalid": "選択が正しくありません。もう一度入力してください。",
			"saved": "設定を保存しました。", "zh": "中文", "ja": "日本語", "en": "English",
			"models": "モデル管理", "current": "現在のモデル：", "running": "実行中", "missing": "未ダウンロード",
			"cached": "ダウンロード済み（使用時に検証）", "missingPython": "ダウンロード済み（Python 依存関係なし）",
			"chooseModel": "番号を選択、q で終了：", "modelUse": "現在のモデルに設定（検証）",
			"modelDownloadSelect": "ダウンロードして選択", "modelDownloadOnly": "選択せずにダウンロード",
			"modelRedownload": "再ダウンロード", "modelDelete": "モデルを削除", "confirmRedownload": "キャッシュを削除して再ダウンロードしますか？ [y/N] ",
			"confirmDelete": "このモデルのキャッシュを削除しますか？ [y/N] ", "operationFailed": "操作に失敗しました：", "deleteFailed": "削除に失敗しました：",
			"selected": "現在のモデル：", "prepared": "モデルを準備しました：", "deleted": "モデルキャッシュを削除しました。", "modelInvalid": "選択が正しくありません。もう一度入力してください。", "modelDetail": "現在：", "state": "状態：", "select": "選択：",
		},
		"en": {
			"title": "trn settings", "kana": "Japanese kana readings", "on": "On", "off": "Off",
			"target": "Default target language", "none": "Not set", "language": "Interface language",
			"back": "Back", "prompt": "Choose and press Enter: ", "invalid": "Invalid choice. Try again.",
			"saved": "Settings saved.", "zh": "中文", "ja": "日本語", "en": "English",
			"models": "Model manager", "current": "Current model: ", "running": "Running", "missing": "Not downloaded",
			"cached": "Downloaded (verify before use)", "missingPython": "Downloaded (Python dependencies missing)",
			"chooseModel": "Choose a model number, or q to quit: ", "modelUse": "Use this model (verify files)",
			"modelDownloadSelect": "Download and use", "modelDownloadOnly": "Download without switching",
			"modelRedownload": "Redownload", "modelDelete": "Delete model", "confirmRedownload": "Delete cache and download again? [y/N] ",
			"confirmDelete": "Delete this model cache? [y/N] ", "operationFailed": "Operation failed: ", "deleteFailed": "Delete failed: ",
			"selected": "Current model: ", "prepared": "Model prepared: ", "deleted": "Model cache deleted.", "modelInvalid": "Invalid choice. Try again.", "modelDetail": "Current: ", "state": "Status: ", "select": "Choice: ",
		},
	}
	if value, ok := messages[lang][key]; ok {
		return value
	}
	return messages["en"][key]
}

func runSettings(args []string) error {
	if len(args) != 0 {
		return errors.New("用法：trn settings")
	}
	if !fileIsTerminal(os.Stdin) {
		return errors.New("trn settings 需要交互式终端；请直接运行 trn settings")
	}
	return settingsMenu(bufio.NewReader(os.Stdin), os.Stdout, settingsPath())
}

func settingsMenu(input *bufio.Reader, output io.Writer, path string) error {
	for {
		settings, err := readSettings(path)
		if err != nil {
			return err
		}
		lang := settings.UILanguage
		kana := settingsText(lang, "off")
		if settings.Kana {
			kana = settingsText(lang, "on")
		}
		target := settings.Target
		if target == "" {
			target = settingsText(lang, "none")
		}
		fmt.Fprintf(output, "\n%s\n1. %s: %s\n2. %s: %s\n3. %s: %s\n0. %s\n%s",
			settingsText(lang, "title"), settingsText(lang, "kana"), kana,
			settingsText(lang, "target"), target, settingsText(lang, "language"),
			settingsText(lang, lang), settingsText(lang, "back"), settingsText(lang, "prompt"))
		choice, err := input.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		switch strings.TrimSpace(choice) {
		case "0":
			return nil
		case "1":
			value := "off"
			if !settings.Kana {
				value = "on"
			}
			if err := setCLISetting(path, "kana", value); err != nil {
				return err
			}
			fmt.Fprintln(output, settingsText(lang, "saved"))
		case "2":
			if err := chooseSetting(input, output, path, "target", []string{"zh", "ja", "en", "none"}, lang); err != nil {
				return err
			}
		case "3":
			if err := chooseSetting(input, output, path, "ui-language", []string{"zh", "ja", "en"}, lang); err != nil {
				return err
			}
		case "":
			if errors.Is(err, io.EOF) {
				return nil
			}
			fmt.Fprintln(output, settingsText(lang, "invalid"))
		default:
			fmt.Fprintln(output, settingsText(lang, "invalid"))
		}
	}
}

func chooseSetting(input *bufio.Reader, output io.Writer, path, setting string, values []string, lang string) error {
	fmt.Fprintln(output)
	for i, value := range values {
		label := value
		if value == "none" {
			label = settingsText(lang, "none")
		} else if setting == "ui-language" {
			label = settingsText(lang, value)
		}
		fmt.Fprintf(output, "%d. %s\n", i+1, label)
	}
	fmt.Fprintf(output, "0. %s\n%s", settingsText(lang, "back"), settingsText(lang, "prompt"))
	choice, err := input.ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	index, parseErr := strconv.Atoi(strings.TrimSpace(choice))
	if parseErr != nil || index < 0 || index > len(values) {
		fmt.Fprintln(output, settingsText(lang, "invalid"))
		return nil
	}
	if index == 0 {
		return nil
	}
	if err := setCLISetting(path, setting, values[index-1]); err != nil {
		return err
	}
	fmt.Fprintln(output, settingsText(lang, "saved"))
	return nil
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
	case "ui-language":
		if value != "zh" && value != "ja" && value != "en" {
			return errors.New("界面语言只支持 zh、ja、en")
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
	case "ui-language":
		settings.UILanguage = value
	}
	if err := writeConfig(path, settings); err != nil {
		return err
	}
	return nil
}
