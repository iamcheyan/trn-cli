package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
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
		return settings, fmt.Errorf(localText(systemUILanguage(), "读取 CLI 设置失败：%w", "CLI 設定を読み込めません：%w", "Could not read CLI settings: %w"), err)
	}
	if settings.Target != "" && !validLang(settings.Target) {
		return settings, errors.New(localText(settings.UILanguage, "CLI 设置中的默认目标语言必须为 zh、ja 或 en", "CLI 設定の既定の翻訳先は zh、ja、en のいずれかです", "The default target in CLI settings must be zh, ja or en"))
	}
	if settings.UILanguage != "zh" && settings.UILanguage != "ja" && settings.UILanguage != "en" {
		settings.UILanguage = systemUILanguage()
	}
	return settings, nil
}

func currentUILanguage() string {
	if settings, err := readSettings(settingsPath()); err == nil {
		return settings.UILanguage
	}
	return systemUILanguage()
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
			"back": "返回", "exit": "退出", "active": "当前选用", "keys": "↑/↓ 移动 · 回车确认 · ← 返回 / q 退出当前菜单",
			"installUpdate": "安装更新",
			"firstModel":    "还没有下载模型。请运行 trn model，选择一个模型下载并使用。",
			"selectModel":   "当前模型尚未下载。请运行 trn model，下载或选用一个已下载的模型。",
			"saved":         "设置已保存。", "zh": "中文", "ja": "日本語", "en": "English",
			"models": "模型管理", "current": "当前模型：", "running": "运行中", "missing": "未下载",
			"cached": "已下载（使用前校验）", "missingPython": "已下载（缺 Python 依赖）",
			"chooseModel": "选择模型编号，q 退出：", "modelUse": "设为当前模型（验证文件）",
			"modelDownloadSelect": "下载并设为当前模型", "modelDownloadOnly": "仅下载，不切换",
			"modelRedownload": "检查并修复缓存", "modelDelete": "删除模型",
			"confirmDelete": "确定删除此模型缓存？", "operationFailed": "操作失败：", "deleteFailed": "删除失败：",
			"selected": "当前模型：", "prepared": "模型已准备：", "deleted": "模型缓存已删除。", "modelInvalid": "无效选择，请重试。", "modelDetail": "当前：", "state": "状态：", "select": "选择：",
		},
		"ja": {
			"title": "trn 設定", "kana": "日本語の読み仮名", "on": "オン", "off": "オフ",
			"target": "既定の翻訳先", "none": "未設定", "language": "表示言語",
			"back": "戻る", "exit": "終了", "active": "選択中", "keys": "↑/↓ 移動 · Enter 決定 · ←/q メニューを閉じる",
			"installUpdate": "更新をインストール",
			"firstModel":    "モデルがありません。trn model でダウンロードして使用するモデルを選んでください。",
			"selectModel":   "選択中のモデルが未ダウンロードです。trn model でダウンロードするか、取得済みのモデルを選んでください。",
			"saved":         "設定を保存しました。", "zh": "中文", "ja": "日本語", "en": "English",
			"models": "モデル管理", "current": "現在のモデル：", "running": "実行中", "missing": "未ダウンロード",
			"cached": "ダウンロード済み（使用時に検証）", "missingPython": "ダウンロード済み（Python 依存関係なし）",
			"chooseModel": "番号を選択、q で終了：", "modelUse": "現在のモデルに設定（検証）",
			"modelDownloadSelect": "ダウンロードして選択", "modelDownloadOnly": "選択せずにダウンロード",
			"modelRedownload": "キャッシュを検証して修復", "modelDelete": "モデルを削除",
			"confirmDelete": "このモデルのキャッシュを削除しますか？", "operationFailed": "操作に失敗しました：", "deleteFailed": "削除に失敗しました：",
			"selected": "現在のモデル：", "prepared": "モデルを準備しました：", "deleted": "モデルキャッシュを削除しました。", "modelInvalid": "選択が正しくありません。もう一度入力してください。", "modelDetail": "現在：", "state": "状態：", "select": "選択：",
		},
		"en": {
			"title": "trn settings", "kana": "Japanese kana readings", "on": "On", "off": "Off",
			"target": "Default target language", "none": "Not set", "language": "Interface language",
			"back": "Back", "exit": "Exit", "active": "Selected", "keys": "↑/↓ Move · Enter Confirm · ←/q Close menu",
			"installUpdate": "Install update",
			"firstModel":    "No model is downloaded. Run trn model to choose a model and download it.",
			"selectModel":   "The selected model is missing. Run trn model to download it or choose a downloaded model.",
			"saved":         "Settings saved.", "zh": "中文", "ja": "日本語", "en": "English",
			"models": "Model manager", "current": "Current model: ", "running": "Running", "missing": "Not downloaded",
			"cached": "Downloaded (verify before use)", "missingPython": "Downloaded (Python dependencies missing)",
			"chooseModel": "Choose a model number, or q to quit: ", "modelUse": "Use this model (verify files)",
			"modelDownloadSelect": "Download and use", "modelDownloadOnly": "Download without switching",
			"modelRedownload": "Check and repair cache", "modelDelete": "Delete model",
			"confirmDelete": "Delete this model cache?", "operationFailed": "Operation failed: ", "deleteFailed": "Delete failed: ",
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
		return uiError("用法：trn settings", "使い方：trn settings", "Usage: trn settings")
	}
	return terminalMenu("settings", func(pick menuPicker) error {
		return settingsMenu(pick, settingsPath())
	})
}

func settingsMenu(pick menuPicker, path string) error {
	selected := 0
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
			target = "none"
		}
		choices := []string{
			settingsText(lang, "kana") + " · " + kana,
			settingsText(lang, "target") + " · " + settingsText(lang, target),
			settingsText(lang, "language") + " · " + settingsText(lang, lang),
			settingsText(lang, "exit"),
		}
		choice, err := pick(settingsText(lang, "title"), lang, choices, selected)
		if err != nil || choice < 0 || choice == 3 {
			return err
		}
		selected = choice
		switch choice {
		case 0:
			value := "on"
			if settings.Kana {
				value = "off"
			}
			err = setCLISetting(path, "kana", value)
		case 1:
			err = chooseSetting(pick, path, "target", []string{"zh", "ja", "en", "none"}, target, lang)
		case 2:
			err = chooseSetting(pick, path, "ui-language", []string{"zh", "ja", "en"}, lang, lang)
		}
		if err != nil {
			return err
		}
	}
}

func chooseSetting(pick menuPicker, path, setting string, values []string, current, lang string) error {
	title := "target"
	if setting == "ui-language" {
		title = "language"
	}
	choices := make([]string, 0, len(values)+1)
	selected := 0
	for i, value := range values {
		choices = append(choices, settingsText(lang, value))
		if value == current {
			selected = i
		}
	}
	choices = append(choices, settingsText(lang, "back"))
	index, err := pick(settingsText(lang, title), lang, choices, selected)
	if err != nil || index < 0 || index == len(values) {
		return err
	}
	return setCLISetting(path, setting, values[index])
}

func setCLISetting(path, name, value string) error {
	switch name {
	case "kana":
		if value != "on" && value != "off" {
			return uiError("kana 只接受 on 或 off", "kana は on または off を指定してください", "kana accepts on or off")
		}
	case "target":
		if value != "none" && !validLang(value) {
			return uiError("target 只接受 zh、ja、en 或 none", "target は zh、ja、en、none のいずれかを指定してください", "target accepts zh, ja, en or none")
		}
	case "ui-language":
		if value != "zh" && value != "ja" && value != "en" {
			return uiError("界面语言只支持 zh、ja、en", "表示言語は zh、ja、en に対応しています", "Supported interface languages are zh, ja and en")
		}
	default:
		return uiError("未知 CLI 设置 %q", "不明な CLI 設定 %q", "Unknown CLI setting %q", name)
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
