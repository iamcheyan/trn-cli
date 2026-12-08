package main

import (
	"bytes"
	"context"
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
		fmt.Fprintln(os.Stderr, "错误：", err)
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
			return fmt.Errorf("trn %s 命令已移除；请运行 trn model 交互管理模型", args[0])
		case "-model", "--model", "-v":
			return fmt.Errorf("命令 %s 已移除；请运行 trn model 或 trn version", args[0])
		}
	}
	fs := flag.NewFlagSet("trn", flag.ContinueOnError)
	target := fs.String("t", "", "目标语言 auto、zh、ja 或 en（覆盖默认设置）")
	source := fs.String("from", "", "源语言 zh、ja 或 en")
	file := fs.String("file", "", "UTF-8 输入文件")
	noKana := fs.Bool("no-kana", false, "本次不显示日语假名注音")
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), `trn — 在本机翻译中文、日语和英语

用法：
  trn -t auto|zh|ja|en [选项] [文本]
  trn -t ja --file article.txt
  cat article.txt | trn -t en
  trn <命令> [参数]        见下方命令列表

命令：
  trn model             用方向键管理、下载、切换和删除模型
  trn settings          用方向键修改假名、默认目标语言和界面语言
  trn start             用当前模型启动本地翻译服务
  trn status            查看服务状态和地址
  trn stop              停止本地翻译服务
  trn version           显示程序、路径、模型和后端信息
  trn update [--check]  从 GitHub 更新程序

选项：
`)
		fs.PrintDefaults()
		fmt.Fprint(fs.Output(), `
示例：
  trn -t ja "今天工作完成了"
  trn --from ja -t zh "お先に失礼します。"
`)
	}
	if len(args) == 0 {
		fs.SetOutput(os.Stdout)
		fs.Usage()
		if hint := modelSetupHint(currentUILanguage()); hint != "" {
			fmt.Fprintln(fs.Output(), "\n"+hint)
		}
		return nil
	}
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	settings, err := readSettings(settingsPath())
	if err != nil {
		return err
	}
	if *target == "" {
		*target = settings.Target
	}
	if *target == "" {
		return errors.New("请指定 -t auto|zh|ja|en，或在 trn settings 中选择默认目标语言")
	}
	if (*target != "auto" && !validLang(*target)) || (*source != "" && !validLang(*source)) {
		return errors.New("源语言支持 zh、ja、en，目标语言还支持 auto")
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
			fmt.Fprint(os.Stderr, "文本：")
		}
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		text = string(data)
	}
	if strings.TrimSpace(text) == "" {
		return errors.New("输入文本为空")
	}
	if *source == "" && *target != "auto" {
		*source = detect(text)
		if *source == *target {
			if *source == "zh" {
				return errors.New("无法确认原文是中文还是日文，请用 --from zh 或 --from ja 指定源语言")
			}
			return fmt.Errorf("自动检测的源语言为 %s，与目标语言相同。若检测有误，请用 --from 指定源语言", *source)
		}
	}
	key, err := readSelection(configPath())
	if err != nil {
		return err
	}
	translateText := translateLong
	if _, ok := nllbModels[key]; ok {
		if err := requireModel(key, settings.UILanguage); err != nil {
			return err
		}
		if err = ensureNLLBRuntime(context.Background()); err != nil {
			return err
		}
		if err := verifyModel(key); err != nil {
			return err
		}
		translateText = func(text, source, target string) (string, error) {
			return translateNLLB(key, modelPath(key), text, source, target)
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
	}
	if *target == "auto" {
		out, err := autoTranslate(text, *source, translateText, settings.Kana && !*noKana)
		if err != nil {
			return err
		}
		fmt.Println(out)
		return nil
	}
	out, err := translateText(text, *source, *target)
	if err != nil {
		return err
	}
	if settings.Kana && !*noKana {
		term := os.Getenv("TERM")
		color := os.Getenv("NO_COLOR") == "" && term != "" && term != "dumb"
		if *target == "ja" {
			out = addKana(out, color && fileIsTerminal(os.Stdout))
		}
		if *source == "ja" && *target == "zh" {
			fmt.Fprintln(os.Stderr, "日语原文：")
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
		fmt.Printf("本地翻译服务已在运行：http://%s\n", net.JoinHostPort(state.Host, strconv.Itoa(state.Port)))
		return nil
	}
	if err := requireModel(key, currentUILanguage()); err != nil {
		return err
	}
	if err := verifyModel(key); err != nil {
		return err
	}
	if running {
		fmt.Printf("切换模型：%s → %s\n", state.Model, key)
		if err := stopServer(); err != nil {
			return err
		}
		for i := 0; i < 40 && apiHealthy(); i++ {
			time.Sleep(100 * time.Millisecond)
		}
		if apiHealthy() {
			return errors.New("旧翻译服务未能停止；请运行 trn stop 后重试")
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
				fmt.Printf("本地翻译服务：http://%s\n", net.JoinHostPort(state.Host, strconv.Itoa(state.Port)))
			}
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("等待本地翻译服务启动超时；查看 %s", logPath)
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
		return "", errors.New("模型没有返回译文")
	}
	return strings.TrimSpace(value.Choices[0].Message.Content), nil
}
func stopServer() error {
	state, err := readRuntime()
	if err != nil {
		fmt.Println("本地服务未运行")
		return nil
	}
	if err := terminatePID(state.Pid); err != nil {
		return err
	}
	for i := 0; i < 50 && apiHealthy(); i++ {
		time.Sleep(100 * time.Millisecond)
	}
	_ = os.Remove(runtimePath())
	fmt.Println("已停止本地翻译服务")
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
