package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// The browser bridge uses the running loopback Gemma server or cached NLLB files.
// It does not start servers, download files, or accept backend URLs from a page.
const browserMessageLimit = 32 * 1024

type browserRequest struct {
	Op     string `json:"op"`
	Text   string `json:"text"`
	Source string `json:"source"`
	Target string `json:"target"`
	Model  string `json:"model"`
}

type browserReply struct {
	OK        bool     `json:"ok"`
	Error     string   `json:"error,omitempty"`
	Protocol  int      `json:"protocol,omitempty"`
	Model     string   `json:"model,omitempty"`
	Languages []string `json:"languages,omitempty"`
	MaxChars  int      `json:"maxChars,omitempty"`
	Text      string   `json:"text,omitempty"`
}

type browserServer struct {
	Model      string
	Structured bool
}

func newBrowserClient() *http.Client {
	var dialed atomic.Bool
	dialer := net.Dialer{}
	return &http.Client{
		Transport: &http.Transport{
			// Require completion to use the connection that reported the model.
			// If the server restarts after /props, fail instead of sending text to its replacement.
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				if dialed.Swap(true) {
					return nil, errors.New("local backend connection changed")
				}
				return dialer.DialContext(ctx, network, addr)
			},
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return errors.New("local backend redirect rejected") },
	}
}

func browserHTTP(ctx context.Context, client *http.Client, method, endpoint string, payload any, result any) error {
	_, port, err := net.SplitHostPort(serverAddr())
	if err != nil {
		return errors.New("本机端口无效")
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil || portNumber < 1 || portNumber > 65535 {
		return errors.New("本机端口无效")
	}
	var body bytes.Buffer
	if payload != nil {
		if err := json.NewEncoder(&body).Encode(payload); err != nil {
			return err
		}
	}
	address := net.JoinHostPort(host, strconv.Itoa(portNumber))
	req, err := http.NewRequestWithContext(ctx, method, "http://"+address+endpoint, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return errors.New("本机服务不可用，请先运行 trn start")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("本机服务返回 HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return errors.New("读取本机响应失败")
	}
	if err := json.Unmarshal(data, result); err != nil {
		return errors.New("本机服务协议不兼容")
	}
	return nil
}

func browserGemmaServer(ctx context.Context, client *http.Client, key string) (browserServer, error) {
	var props struct {
		ModelPath  string `json:"model_path"`
		ModelAlias string `json:"model_alias"`
		Template   string `json:"chat_template"`
	}
	if err := browserHTTP(ctx, client, "GET", "/props", nil, &props); err != nil {
		return browserServer{}, err
	}
	// A server alias can be arbitrary. Check the actual reported model path.
	matches := filepath.Base(props.ModelPath) == models[key].file
	if override := os.Getenv("TRN_MODEL_PATH"); override != "" {
		// trn start uses an absolute path. A basename alone cannot identify an override.
		expected, err := filepath.Abs(override)
		if err != nil {
			return browserServer{}, err
		}
		matches = filepath.IsAbs(props.ModelPath) && filepath.Clean(props.ModelPath) == expected
	}
	if !matches {
		return browserServer{}, fmt.Errorf("本机服务未加载所选模型 %s，请运行 trn start", key)
	}
	if !strings.Contains(props.Template, "source_lang_code") || !strings.Contains(props.Template, "target_lang_code") {
		return browserServer{}, errors.New("本机服务未使用兼容的 TranslateGemma 翻译模板")
	}
	name := props.ModelAlias
	if name == "" {
		name = props.ModelPath
	}
	return browserServer{Model: name, Structured: strings.Contains(props.Template, `content["type"]`) || strings.Contains(props.Template, `content['type']`)}, nil
}

func handleBrowserRequest(ctx context.Context, request browserRequest) browserReply {
	fail := func(err error) browserReply { return browserReply{Error: err.Error()} }
	if request.Op != "capabilities" && request.Op != "translate" {
		return fail(errors.New("未知操作"))
	}
	if request.Op == "translate" {
		if !utf8.ValidString(request.Text) || strings.TrimSpace(request.Text) == "" || utf8.RuneCountInString(request.Text) > 700 {
			return fail(errors.New("文本须为 1–700 Unicode 码点"))
		}
		if !validLang(request.Target) || (request.Source != "auto" && !validLang(request.Source)) {
			return fail(errors.New("语言仅支持 auto/zh/ja/en，目标语言须明确指定"))
		}
	}
	key, err := readSelection(configPath())
	if err != nil {
		return fail(err)
	}
	capabilities := request.Op == "capabilities"
	if !capabilities && request.Model != key {
		return fail(errors.New("模型已改变，请重新连接后翻译"))
	}
	source := request.Source
	if source == "auto" {
		source = detect(request.Text)
		if source == "zh" && source == request.Target {
			return fail(errors.New("无法确认源语言，请在扩展设置中手动选择中文或日语"))
		}
	}
	reply := browserReply{OK: true, Model: key, Text: request.Text}
	if capabilities {
		reply = browserReply{OK: true, Protocol: 1, Model: key, Languages: []string{"zh", "ja", "en"}, MaxChars: 700}
	}
	if model, ok := nllbModels[key]; ok {
		dir, err := filepath.Abs(modelPath(key))
		if err != nil {
			return fail(err)
		}
		if err := validateNLLB(ctx, key, dir, model); err != nil {
			return fail(err)
		}
		if capabilities {
			if err := checkNLLBRuntimeContext(ctx); err != nil {
				return fail(err)
			}
		} else if source != request.Target {
			reply.Text, err = translateNLLBContext(ctx, key, dir, request.Text, source, request.Target)
			if err != nil {
				return fail(err)
			}
		}
		return reply
	}
	client := newBrowserClient()
	defer client.CloseIdleConnections()
	server, err := browserGemmaServer(ctx, client, key)
	if err != nil {
		return fail(err)
	}
	if capabilities || source == request.Target {
		return reply
	}
	reply.Text, err = translateBrowserGemma(ctx, client, server, request, source)
	if err != nil {
		return fail(err)
	}
	return reply
}

func translateBrowserGemma(ctx context.Context, client *http.Client, server browserServer, request browserRequest, source string) (string, error) {
	var payload any = struct {
		Model string `json:"model"`
		completionRequest
	}{server.Model, translationRequest(request.Text, source, request.Target)}
	if server.Structured {
		payload = map[string]any{
			"model": server.Model,
			"messages": []any{map[string]any{"role": "user", "content": []any{map[string]string{
				"type": "text", "source_lang_code": source, "target_lang_code": request.Target, "text": request.Text,
			}}}}, "chat_template_kwargs": map[string]string{"source_lang_code": source, "target_lang_code": request.Target}, "temperature": 0.3, "top_p": 0.95, "max_tokens": 2200, "stream": false,
		}
	}
	var result struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := browserHTTP(ctx, client, "POST", "/v1/chat/completions", payload, &result); err != nil {
		return "", err
	}
	if len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		return "", errors.New("本机模型未返回译文")
	}
	return strings.TrimSpace(result.Choices[0].Message.Content), nil
}

func readBrowserMessage(input io.Reader) (browserRequest, error) {
	var size uint32
	if err := binary.Read(input, binary.NativeEndian, &size); err != nil {
		return browserRequest{}, err
	}
	if size == 0 || size > browserMessageLimit {
		return browserRequest{}, errors.New("native message exceeds limit")
	}
	data := make([]byte, size)
	if _, err := io.ReadFull(input, data); err != nil {
		return browserRequest{}, err
	}
	var request browserRequest
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if !utf8.Valid(data) {
		return browserRequest{}, errors.New("native message is not UTF-8")
	}
	if err := decoder.Decode(&request); err != nil {
		return browserRequest{}, err
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return browserRequest{}, errors.New("invalid trailing native data")
	}
	return request, nil
}

func runBrowserBridge(input io.Reader, output io.Writer) error {
	request, err := readBrowserMessage(input)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	// connectNative disconnect closes stdin. Cancel inference on disconnect.
	go func() { _, _ = io.Copy(io.Discard, input); cancel() }()
	reply := handleBrowserRequest(ctx, request)
	data, err := json.Marshal(reply)
	if err != nil {
		return err
	}
	if err := binary.Write(output, binary.NativeEndian, uint32(len(data))); err != nil {
		return err
	}
	_, err = output.Write(data)
	return err
}
