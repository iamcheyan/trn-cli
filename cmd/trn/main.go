package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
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
	args := os.Args[1:]
	if strings.TrimSuffix(filepath.Base(os.Args[0]), ".exe") == "trn-browser-host" {
		args = []string{"browser-host"}
	}
	if err := run(args); err != nil {
		fmt.Fprintln(os.Stderr, "错误：", err)
		os.Exit(1)
	}
}
func run(args []string) error {
	if len(args) > 0 && args[0] == "browser-host" {
		return runBrowserBridge(os.Stdin, os.Stdout)
	}
	if len(args) > 0 && args[0] == "update" {
		return runUpdate(args[1:])
	}
	if len(args) > 0 {
		switch args[0] {
		case "settings":
			return runSettings(args[1:])
		case "model", "-model", "--model":
			return runModelSelection(args[1:])
		case "-v", "version", "--version", "models", "remove", "download", "start", "status", "stop":
			return runManagement(args[0], args[1:])
		}
		if name, value, ok := strings.Cut(args[0], "="); ok && (name == "model" || name == "-model" || name == "--model") {
			return runModelSelection(append([]string{value}, args[1:]...))
		}
	}
	fs := flag.NewFlagSet("trn", flag.ContinueOnError)
	target := fs.String("t", "", "目标语言 zh、ja 或 en（覆盖默认设置）")
	source := fs.String("from", "", "源语言 zh、ja 或 en")
	file := fs.String("file", "", "UTF-8 输入文件")
	noKana := fs.Bool("no-kana", false, "本次不显示日语假名注音")
	fs.Usage = func() {
		fmt.Fprint(fs.Output(), `trn — 在本机翻译中文、日语和英语

用法：
  trn -t zh|ja|en [选项] [文本]
  trn -t ja --file article.txt
  cat article.txt | trn -t en
  trn <命令> [参数]        见下方命令列表

命令：
  trn model [ID]        选择模型；不带 ID 时按提示输入编号
  trn models            列出模型和缓存路径
  trn download [ID]     下载并校验模型，不切换选择
  trn remove [ID]       删除模型缓存
  trn start [ID]        启动 Gemma 本地服务
  trn status            查看 Gemma 服务状态
  trn stop              停止 Gemma 服务
  trn settings [list]   查看或修改保存的设置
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
		return errors.New("请指定 -t zh|ja|en，或用 trn settings set target 保存默认目标语言")
	}
	if !validLang(*target) || (*source != "" && !validLang(*source)) {
		return errors.New("语言代码仅支持 zh、ja、en")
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
	if *source == "" {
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
	var out string
	if _, ok := nllbModels[key]; ok {
		if err = checkNLLBRuntime(); err != nil {
			return err
		}
		path, err := ensureModel(key)
		if err != nil {
			return err
		}
		out, err = translateNLLB(key, path, text, *source, *target)
		if err != nil {
			return err
		}
	} else {
		if err := startServer(key); err != nil {
			return err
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
func serverAddr() string {
	if p := os.Getenv("TRN_PORT"); p != "" {
		return host + ":" + p
	}
	return host + ":" + port
}
func healthy() bool {
	c := http.Client{Timeout: 700 * time.Millisecond}
	r, e := c.Get("http://" + serverAddr() + "/health")
	if e != nil {
		return false
	}
	defer r.Body.Close()
	return r.StatusCode == 200
}
func startServer(key string) error {
	bin, e := ensureRuntime()
	if e != nil {
		return e
	}
	running := healthy()
	if running && serverModel() == key && os.Getenv("TRN_MODEL_PATH") == "" {
		return nil
	}
	path, e := ensureModel(key)
	if e != nil {
		return e
	}
	if running {
		if e := stopServer(); e != nil {
			return e
		}
		for i := 0; i < 40 && healthy(); i++ {
			time.Sleep(100 * time.Millisecond)
		}
		if healthy() {
			return errors.New("旧模型服务未能停止；请运行 trn stop 后重试")
		}
	}
	threads := runtime.NumCPU()
	if threads > 8 {
		threads = 8
	}
	listenPort := serverAddr()[strings.LastIndex(serverAddr(), ":")+1:]
	cmd := exec.Command(bin, "--host", host, "--port", listenPort, "--model", path, "--ctx-size", "4096", "--threads", fmt.Sprint(threads), "--jinja")
	cmd.Stdin = nil
	cmd.Dir = filepath.Dir(bin)
	cmd.Env = append(os.Environ(), runtimeLibraryEnv(filepath.Dir(bin))...)
	logDir := modelCacheDir(key)
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return err
	}
	logPath := filepath.Join(logDir, "server.log")
	log, _ := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if log != nil {
		defer log.Close()
		cmd.Stdout = log
		cmd.Stderr = log
	}
	setDetached(cmd)
	if e = cmd.Start(); e != nil {
		return e
	}
	pidPath := filepath.Join(cacheRoot(), "server.pid")
	_ = os.WriteFile(pidPath, []byte(fmt.Sprint(cmd.Process.Pid)), 0600)
	_ = os.WriteFile(filepath.Join(cacheRoot(), "server.profile"), []byte(key), 0600)
	go cmd.Wait()
	for i := 0; i < 600; i++ {
		if healthy() {
			return nil
		}
		time.Sleep(500 * time.Millisecond)
	}
	return fmt.Errorf("等待 llama-server 启动超时；查看 %s", logPath)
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
	req, err := http.NewRequest("POST", "http://"+serverAddr()+"/v1/chat/completions", bytes.NewReader(body))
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
	b, e := os.ReadFile(filepath.Join(cacheRoot(), "server.pid"))
	if e != nil {
		fmt.Println("本地服务未运行")
		return nil
	}
	pid, e := strconv.Atoi(strings.TrimSpace(string(b)))
	if e != nil {
		return fmt.Errorf("本地服务 PID 文件无效：%w", e)
	}
	process, e := os.FindProcess(pid)
	if e != nil {
		return e
	}
	if e = process.Kill(); e != nil && !errors.Is(e, os.ErrProcessDone) {
		return e
	}
	_ = os.Remove(filepath.Join(cacheRoot(), "server.pid"))
	fmt.Println("已停止本地模型服务")
	return nil
}

func fileIsTerminal(file *os.File) bool {
	st, e := file.Stat()
	return e == nil && st.Mode()&os.ModeCharDevice != 0
}
