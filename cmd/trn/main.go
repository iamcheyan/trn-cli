package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
)

var version = "dev"

const host = "127.0.0.1"
const port = "47831"

type model struct {
	name, repo, revision, file, hash string
	size                             int64
}

var models = map[string]model{
	"gemma-4b":  {"TranslateGemma 4B Q4_K_M", "bullerwins/translategemma-4b-it-GGUF", "7c938465a870d8624bcfa98a8e4a3510053c19a8", "translategemma-4b-it-Q4_K_M.gguf", "7f7357c14abd9da4eb200b38b05da502cd6e10d7e1d403fbc9f78c19f3209b72", 2489909312},
	"gemma-12b": {"TranslateGemma 12B Q4_K_M", "bullerwins/translategemma-12b-it-GGUF", "d7d1d8cc4ff53d4bc883ef33eae3894f07833b63", "translategemma-12b-it-Q4_K_M.gguf", "9196d728812afbf5efc10b539298585725edc3a4ecc092c22fdde5bbaf41879e", 7300793664},
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, uiText("错误：", "エラー：", "Error:"), err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) > 0 && args[0] == "serve" {
		return runServe(args[1:])
	}
	if len(args) > 0 && args[0] == "update" {
		return runUpdate(args[1:])
	}
	if len(args) > 0 {
		switch args[0] {
		case "settings":
			return runSettings(args[1:])
		case "model":
			return runModelSelection(args[1:])
		case "version":
			return runManagement(args[0], args[1:])
		case "start", "status", "stop":
			return runManagement(args[0], args[1:])
		case "download", "models", "remove":
			return uiError("trn %s 命令已移除。请运行 trn model 管理模型", "trn %s は廃止されました。モデルの管理には trn model を使ってください", "trn %s was removed. Run trn model to manage models", args[0])
		case "-model", "--model", "-v":
			return uiError("命令 %s 已移除。请运行 trn model 或 trn version", "%s は廃止されました。trn model または trn version を実行してください", "%s was removed. Run trn model or trn version", args[0])
		}
	}
	fs := flag.NewFlagSet("trn", flag.ContinueOnError)
	lang := currentUILanguage()
	textFor := func(zh, ja, en string) string { return localText(lang, zh, ja, en) }
	target := fs.String("t", "", textFor("目标语言 zh、ja 或 en（覆盖默认设置）", "翻訳先の言語 zh、ja、en（既定の設定より優先）", "Target language zh, ja or en (overrides the default)"))
	source := fs.String("from", "", textFor("源语言 zh、ja 或 en", "原文の言語 zh、ja、en", "Source language zh, ja or en"))
	file := fs.String("file", "", textFor("UTF-8 输入文件", "UTF-8 の入力ファイル", "UTF-8 input file"))
	noKana := fs.Bool("no-kana", false, textFor("本次不显示日语假名注音", "今回だけ読み仮名を表示しない", "Hide Japanese readings for this translation"))
	fs.Usage = func() { printCLIHelp(fs, lang) }
	if len(args) == 0 {
		fs.SetOutput(os.Stdout)
		if hint := modelSetupHint(lang); hint != "" {
			fmt.Fprint(fs.Output(), hint, "\n\n")
		}
		fs.Usage()
		return nil
	}
	if err := parseCLIFlags(fs, args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return uiError("翻译选项无效：%w", "翻訳オプションが無効です：%w", "Invalid translation options: %w", err)
	}
	settings, err := readSettings(settingsPath())
	if err != nil {
		return err
	}
	if *target == "" {
		*target = settings.Target
	}
	if *target == "" {
		return uiError("请指定 -t zh|ja|en，或在 trn settings 中选择默认目标语言", "-t zh|ja|en を指定するか、trn settings で既定の翻訳先を選んでください", "Specify -t zh|ja|en or choose a default target in trn settings")
	}
	if !validLang(*target) || (*source != "" && !validLang(*source)) {
		return uiError("语言代码仅支持 zh、ja、en", "言語コードは zh、ja、en のいずれかを指定してください", "Supported language codes are zh, ja and en")
	}
	text := strings.Join(fs.Args(), " ")
	if *file != "" {
		data, err := os.ReadFile(*file)
		if err != nil {
			return err
		}
		text = string(data)
	} else if text == "" {
		if st, _ := os.Stdin.Stat(); st != nil && st.Mode()&os.ModeCharDevice != 0 {
			fmt.Fprint(os.Stderr, textFor("文本：", "原文：", "Text: "))
		}
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		text = string(data)
	}
	if strings.TrimSpace(text) == "" {
		return uiError("输入文本为空", "原文が入力されていません", "No input text was provided")
	}
	if *source == "" {
		*source = detect(text)
		if *source == *target {
			if *source == "zh" {
				return uiError("无法确认原文是中文还是日文，请用 --from zh 或 --from ja 指定源语言", "原文が中国語か日本語かを判別できません。--from zh または --from ja を指定してください", "Could not distinguish Chinese from Japanese. Specify --from zh or --from ja")
			}
			return uiError("自动检测的源语言为 %s，与目标语言相同。若检测有误，请用 --from 指定源语言", "自動判定した原文の言語 %s が翻訳先と同じです。判定が違う場合は --from を指定してください", "The detected source language %s matches the target. If detection is incorrect, specify --from", *source)
		}
	}
	key, err := readSelection(configPath())
	if err != nil {
		return err
	}
	var out string
	if _, ok := nllbModels[key]; ok {
		if err := requireModel(key, settings.UILanguage); err != nil {
			return err
		}
		if err = checkNLLBRuntime(); err != nil {
			return err
		}
		if err := verifyModel(key); err != nil {
			return err
		}
		out, err = translateNLLB(key, modelPath(key), text, *source, *target)
		if err != nil {
			return err
		}
	} else {
		if state, err := readRuntime(); err == nil && state.Model != key {
			// The saved selection changed; restart the service on the new model.
			if err := startServer(key); err != nil {
				return err
			}
		} else if !llamaHealthy() {
			if err := startServer(key); err != nil {
				return err
			}
		}
		out, err = translateLong(text, *source, *target)
		if err != nil {
			return err
		}
	}
	if settings.Kana && !*noKana {
		term := os.Getenv("TERM")
		color := os.Getenv("NO_COLOR") == "" && term != "" && term != "dumb"
		if *target == "ja" {
			out = addKana(out, color && fileIsTerminal(os.Stdout))
		}
		if *source == "ja" && *target == "zh" {
			fmt.Fprintln(os.Stderr, textFor("日语原文：", "日本語の原文：", "Japanese source:"))
			fmt.Fprintln(os.Stderr, addKana(text, color && fileIsTerminal(os.Stderr)))
		}
	}
	fmt.Println(out)
	return nil
}
func validLang(s string) bool { return s == "zh" || s == "ja" || s == "en" }
func cacheRoot() string {
	if x := os.Getenv("XDG_CACHE_HOME"); x != "" {
		return filepath.Join(x, "trn", "models")
	}
	if runtime.GOOS == "windows" && os.Getenv("LOCALAPPDATA") != "" {
		return filepath.Join(os.Getenv("LOCALAPPDATA"), "trn", "models")
	}
	h, _ := os.UserHomeDir()
	return filepath.Join(h, ".cache", "trn", "models")
}
func llamaHealthy() bool {
	client := http.Client{Timeout: 700 * time.Millisecond}
	resp, err := client.Get("http://" + llamaAddr() + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

// startServer makes sure the local HTTP API and its inference backend are
// running for the selected model. The API is the only endpoint the browser
// extension uses; llama-server stays on an internal loopback port.
func startServer(key string) error {
	state, stateErr := readRuntime()
	running := stateErr == nil && apiHealthy()
	if running && state.Model == key {
		fmt.Printf(uiText("本地翻译服务已在运行：http://%s\n", "ローカル翻訳サービスは起動済みです：http://%s\n", "Local translation service is already running: http://%s\n"), net.JoinHostPort(state.Host, strconv.Itoa(state.Port)))
		return nil
	}
	if err := requireModel(key, currentUILanguage()); err != nil {
		return err
	}
	if err := verifyModel(key); err != nil {
		return err
	}
	if running {
		fmt.Printf(uiText("切换模型：%s → %s\n", "モデルを切り替えます：%s → %s\n", "Switching models: %s → %s\n"), state.Model, key)
		if err := stopServer(); err != nil {
			return err
		}
		for i := 0; i < 40 && apiHealthy(); i++ {
			time.Sleep(100 * time.Millisecond)
		}
		if apiHealthy() {
			return uiError("旧翻译服务未能停止。请运行 trn stop 后重试", "以前の翻訳サービスを停止できませんでした。trn stop を実行してから再試行してください", "Could not stop the previous translation service. Run trn stop and try again")
		}
	}
	executable, err := os.Executable()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cacheRoot(), 0700); err != nil {
		return err
	}
	logPath := filepath.Join(cacheRoot(), "api.log")
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer log.Close()
	cmd := exec.Command(executable, "serve", "--model", key)
	cmd.Stdin = nil
	cmd.Stdout = log
	cmd.Stderr = log
	setDetached(cmd)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	for i := 0; i < 600; i++ {
		if apiHealthy() {
			if state, err := readRuntime(); err == nil {
				fmt.Printf(uiText("本地翻译服务：http://%s\n", "ローカル翻訳サービス：http://%s\n", "Local translation service: http://%s\n"), net.JoinHostPort(state.Host, strconv.Itoa(state.Port)))
			}
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return uiError("等待本地翻译服务启动超时。请查看 %s", "ローカル翻訳サービスの起動がタイムアウトしました。%s を確認してください", "The local translation service took too long to start. Check %s", logPath)
}

type completionMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type completionRequest struct {
	Messages           []completionMessage `json:"messages"`
	ChatTemplateKwargs map[string]string   `json:"chat_template_kwargs"`
	Temperature        float64             `json:"temperature"`
	TopP               float64             `json:"top_p"`
	MaxTokens          int                 `json:"max_tokens"`
	Stream             bool                `json:"stream"`
}

func translationRequest(text, source, target string) completionRequest {
	return completionRequest{
		Messages: []completionMessage{{Role: "user", Content: text}},
		ChatTemplateKwargs: map[string]string{
			"source_lang_code": source,
			"target_lang_code": target,
		},
		Temperature: 0.3,
		TopP:        0.95,
		MaxTokens:   2200,
	}
}

func translate(text, source, target string) (string, error) {
	body, err := json.Marshal(translationRequest(text, source, target))
	if err != nil {
		return "", err
	}
	req, err := http.NewRequest("POST", "http://"+llamaAddr()+"/v1/chat/completions", bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: time.Hour}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode/100 != 2 {
		return "", fmt.Errorf("llama-server HTTP %d: %s", resp.StatusCode, data)
	}
	var value struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(data, &value); err != nil {
		return "", err
	}
	if len(value.Choices) == 0 {
		return "", uiError("模型没有返回译文", "モデルから翻訳結果が返りませんでした", "The model returned no translation")
	}
	return strings.TrimSpace(value.Choices[0].Message.Content), nil
}
func stopServer() error {
	state, err := readRuntime()
	if err != nil {
		fmt.Println(uiText("本地服务未运行", "ローカルサービスは停止しています", "The local service is not running"))
		return nil
	}
	if err := terminatePID(state.Pid); err != nil {
		return err
	}
	for i := 0; i < 50 && apiHealthy(); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	_ = os.Remove(runtimePath())
	fmt.Println(uiText("已停止本地翻译服务", "ローカル翻訳サービスを停止しました", "Stopped the local translation service"))
	return nil
}

func terminatePID(pid int) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	if err := process.Signal(syscall.SIGTERM); err != nil {
		if err := process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			return err
		}
	}
	return nil
}

func fileIsTerminal(file *os.File) bool {
	st, e := file.Stat()
	return e == nil && st.Mode()&os.ModeCharDevice != 0
}
