package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"
)

// The local HTTP API is the only channel the browser extension uses. It binds
// to loopback and accepts cross-origin requests from browser extension origins
// only, so a web page cannot spend the user's CPU by calling it.
const (
	apiProtocol   = 2
	apiMaxBody    = 64 << 10
	apiMaxChars   = 700
	apiPortRange  = 100
	apiStartWait  = 30 * time.Second
	apiReadHeader = 10 * time.Second
)

type runtimeState struct {
	Version   string `json:"version"`
	Model     string `json:"model"`
	Host      string `json:"host"`
	Port      int    `json:"port"`
	Pid       int    `json:"pid"`
	LlamaPort int    `json:"llamaPort,omitempty"`
}

func runtimePath() string {
	return filepath.Join(filepath.Dir(cacheRoot()), "server.json")
}

func readRuntime() (runtimeState, error) {
	var state runtimeState
	data, err := os.ReadFile(runtimePath())
	if err != nil {
		return state, err
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return state, err
	}
	if state.Host == "" || state.Port == 0 {
		return state, uiError("运行状态文件无效", "サービスの状態ファイルが無効です", "The service state file is invalid")
	}
	return state, nil
}

func writeRuntime(state runtimeState) error {
	path := runtimePath()
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".server-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

func runtimeAPIBase() string {
	state, err := readRuntime()
	if err != nil {
		return ""
	}
	return "http://" + net.JoinHostPort(state.Host, strconv.Itoa(state.Port))
}

// apiHealthy reports whether the local translation API is serving the model.
func apiHealthy() bool {
	base := runtimeAPIBase()
	if base == "" {
		return false
	}
	client := http.Client{Timeout: 700 * time.Millisecond}
	resp, err := client.Get(base + "/health")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func llamaAddr() string {
	if p := os.Getenv("TRN_LLAMA_PORT"); p != "" {
		return host + ":" + p
	}
	if state, err := readRuntime(); err == nil && state.LlamaPort != 0 {
		return host + ":" + strconv.Itoa(state.LlamaPort)
	}
	if p := os.Getenv("TRN_PORT"); p != "" {
		return host + ":" + p
	}
	return host + ":" + port
}

func apiListenPort() int {
	if p := os.Getenv("TRN_PORT"); p != "" {
		if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 {
			return n
		}
	}
	return 47831
}

// listenAPI binds the preferred port and falls back through a small range so a
// second user or a leftover process does not block translation.
func listenAPI(preferred int) (net.Listener, error) {
	var lastErr error
	for offset := 0; offset < apiPortRange; offset++ {
		address := net.JoinHostPort(host, strconv.Itoa(preferred+offset))
		listener, err := net.Listen("tcp", address)
		if err == nil {
			return listener, nil
		}
		lastErr = err
	}
	return nil, uiError("无法为本地翻译服务找到可用端口：%w",
		"ローカル翻訳サービスで使用できるポートが見つかりません：%w",
		"No available port found for the local translation service: %w", lastErr)
}

func freeLoopbackPort() (int, error) {
	listener, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return 0, err
	}
	defer listener.Close()
	return listener.Addr().(*net.TCPAddr).Port, nil
}

func extensionOrigin(origin string) bool {
	return strings.HasPrefix(origin, "chrome-extension://") || strings.HasPrefix(origin, "moz-extension://")
}

func apiCORS(w http.ResponseWriter, r *http.Request) bool {
	origin := r.Header.Get("Origin")
	w.Header().Set("Vary", "Origin")
	if origin == "" {
		// curl, tests and other local tools do not send an Origin header.
		return true
	}
	if !extensionOrigin(origin) {
		http.Error(w, `{"error":"只允许浏览器扩展访问本地翻译服务"}`, http.StatusForbidden)
		return false
	}
	w.Header().Set("Access-Control-Allow-Origin", origin)
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.Header().Set("Access-Control-Max-Age", "600")
	return true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func apiError(w http.ResponseWriter, status int, err error) {
	writeJSON(w, status, map[string]string{"error": err.Error()})
}

type apiServer struct {
	key      string
	llamaPID int
}

func (s apiServer) translate(text, source, target string) (string, error) {
	source = canonicalLang(source)
	if source == target {
		return text, nil
	}
	if _, ok := nllbModels[s.key]; ok {
		dir, err := filepath.Abs(modelPath(s.key))
		if err != nil {
			return "", err
		}
		model := nllbModels[s.key]
		if err := validateNLLB(context.Background(), s.key, dir, model); err != nil {
			return "", err
		}
		// Preserve the existing HTTP diagnostics regardless of the CLI language.
		ctx := context.Background()
		if err := checkNLLBRuntimeContext(ctx, "zh"); err != nil {
			return "", err
		}
		return translateNLLBContext(ctx, s.key, dir, text, source, target, "en")
	}
	return translateLong(text, source, target)
}

func canonicalLang(value string) string {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "auto", "":
		return "auto"
	case "zh", "zh-cn", "zh-hans", "zh-hant", "chinese":
		return "zh"
	case "ja", "jp", "japanese":
		return "ja"
	case "en", "english":
		return "en"
	default:
		return strings.ToLower(strings.TrimSpace(value))
	}
}

func (s apiServer) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		if !apiCORS(w, r) {
			return
		}
		if r.Method != http.MethodGet {
			apiError(w, http.StatusMethodNotAllowed, errors.New("只支持 GET"))
			return
		}
		backend := "llama.cpp " + llamaVersion
		if _, ok := nllbModels[s.key]; ok {
			backend = "CTranslate2 CPU INT8"
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "model": s.key, "backend": backend})
	})
	mux.HandleFunc("/capabilities", func(w http.ResponseWriter, r *http.Request) {
		if !apiCORS(w, r) {
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodGet {
			apiError(w, http.StatusMethodNotAllowed, errors.New("只支持 GET"))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{
			"ok": true, "protocol": apiProtocol, "model": s.key,
			"languages": []string{"zh", "ja", "en"}, "maxChars": apiMaxChars, "service": "http",
		})
	})
	mux.HandleFunc("/translate", func(w http.ResponseWriter, r *http.Request) {
		if !apiCORS(w, r) {
			return
		}
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost {
			apiError(w, http.StatusMethodNotAllowed, errors.New("只支持 POST"))
			return
		}
		var request struct {
			Text   string `json:"text"`
			Source string `json:"source_lang"`
			Target string `json:"target_lang"`
		}
		decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, apiMaxBody))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&request); err != nil {
			apiError(w, http.StatusBadRequest, errors.New("请求必须是 JSON：{\"text\":\"...\",\"source_lang\":\"...\",\"target_lang\":\"...\"}"))
			return
		}
		request.Source = canonicalLang(request.Source)
		request.Target = canonicalLang(request.Target)
		if !utf8.ValidString(request.Text) || strings.TrimSpace(request.Text) == "" {
			apiError(w, http.StatusBadRequest, errors.New("text 不能为空"))
			return
		}
		if utf8.RuneCountInString(request.Text) > apiMaxChars {
			apiError(w, http.StatusRequestEntityTooLarge, fmt.Errorf("text 超过 %d 个字符，请分段翻译", apiMaxChars))
			return
		}
		if request.Target != "zh" && request.Target != "ja" && request.Target != "en" {
			apiError(w, http.StatusBadRequest, errors.New("target_lang 只支持 zh、ja、en"))
			return
		}
		if request.Source != "auto" && request.Source != "zh" && request.Source != "ja" && request.Source != "en" {
			apiError(w, http.StatusBadRequest, errors.New("source_lang 只支持 auto、zh、ja、en"))
			return
		}
		source := request.Source
		if source == "auto" {
			source = detect(request.Text)
		}
		translation, err := s.translate(request.Text, source, request.Target)
		if err != nil {
			apiError(w, http.StatusBadGateway, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"translation": translation, "model": s.key})
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		mux.ServeHTTP(w, r)
	})
}

// launchLlama starts the inference server on an internal loopback port that is
// never exposed to browsers.
func launchLlama(key string, port int) (*exec.Cmd, error) {
	bin, err := ensureRuntime()
	if err != nil {
		return nil, err
	}
	path, err := filepath.Abs(modelPath(key))
	if err != nil {
		return nil, err
	}
	threads := runtime.NumCPU()
	if threads > 8 {
		threads = 8
	}
	cmd := exec.Command(bin, "--host", host, "--port", strconv.Itoa(port), "--model", path,
		"--ctx-size", "4096", "--threads", fmt.Sprint(threads), "--jinja")
	cmd.Dir = filepath.Dir(bin)
	cmd.Env = append(os.Environ(), runtimeLibraryEnv(filepath.Dir(bin))...)
	logDir := modelCacheDir(key)
	if err := os.MkdirAll(logDir, 0700); err != nil {
		return nil, err
	}
	logPath := filepath.Join(logDir, "server.log")
	log, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err != nil {
		return nil, err
	}
	cmd.Stdout = log
	cmd.Stderr = log
	setDetached(cmd)
	if err := cmd.Start(); err != nil {
		log.Close()
		return nil, err
	}
	go func() {
		_ = cmd.Wait()
		log.Close()
	}()
	address := net.JoinHostPort(host, strconv.Itoa(port))
	for i := 0; i < 600; i++ {
		client := http.Client{Timeout: 700 * time.Millisecond}
		resp, err := client.Get("http://" + address + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return cmd, nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}
	_ = cmd.Process.Kill()
	return nil, uiError("等待 llama-server 启动超时；查看 %s",
		"llama-server の起動を待機中にタイムアウトしました。%s を確認してください",
		"Timed out waiting for llama-server to start. See %s", logPath)
}

func runServe(args []string) error {
	key, err := parseServeArgs(args)
	if err != nil {
		return err
	}
	if err := requireModel(key, currentUILanguage()); err != nil {
		return err
	}
	if err := verifyModel(key); err != nil {
		return err
	}
	server := apiServer{key: key}
	state := runtimeState{Version: version, Model: key, Host: host, Pid: os.Getpid()}
	if _, nllb := nllbModels[key]; !nllb {
		port, err := freeLoopbackPort()
		if err != nil {
			return err
		}
		cmd, err := launchLlama(key, port)
		if err != nil {
			return err
		}
		server.llamaPID = cmd.Process.Pid
		state.LlamaPort = port
	}
	listener, err := listenAPI(apiListenPort())
	if err != nil {
		if server.llamaPID != 0 {
			_ = killPID(server.llamaPID)
		}
		return err
	}
	state.Port = listener.Addr().(*net.TCPAddr).Port
	if err := writeRuntime(state); err != nil {
		listener.Close()
		if server.llamaPID != 0 {
			_ = killPID(server.llamaPID)
		}
		return err
	}
	httpServer := &http.Server{Handler: server.handler(), ReadHeaderTimeout: apiReadHeader}
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-stop
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = httpServer.Shutdown(ctx)
	}()
	fmt.Printf(uiText("本地翻译服务：http://%s\n", "ローカル翻訳サービス：http://%s\n", "Local translation service: http://%s\n"),
		net.JoinHostPort(state.Host, strconv.Itoa(state.Port)))
	serveErr := httpServer.Serve(listener)
	if server.llamaPID != 0 {
		_ = killPID(server.llamaPID)
	}
	_ = os.Remove(runtimePath())
	if errors.Is(serveErr, http.ErrServerClosed) {
		return nil
	}
	return serveErr
}

func killPID(pid int) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return err
	}
	if err := process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
		return err
	}
	return nil
}

func parseServeArgs(args []string) (string, error) {
	key := ""
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--model":
			if i+1 >= len(args) {
				return "", uiError("--model 需要模型 ID", "--model にはモデル ID が必要です", "--model requires a model ID")
			}
			key = canonicalModel(args[i+1])
			i++
		case "--help", "-h":
			return "", uiError("内部命令：trn serve --model ID", "内部コマンド：trn serve --model ID", "Internal command: trn serve --model ID")
		default:
			return "", uiError("未知参数 %q", "不明な引数 %q", "Unknown argument %q", args[i])
		}
	}
	if key == "" {
		selected, err := readSelection(configPath())
		if err != nil {
			return "", err
		}
		key = selected
	}
	if !validModel(key) {
		return "", uiError("无效模型 ID；请运行 trn model", "モデル ID が無効です。trn model を実行してください",
			"Invalid model ID. Run trn model")
	}
	return key, nil
}
