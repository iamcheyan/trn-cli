package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func isolateBrowserConfig(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TRN_MODEL_PATH", "")
	t.Setenv("TRN_MODEL", "")
}

func TestBrowserBridgeGemma(t *testing.T) {
	for _, structured := range []bool{false, true} {
		t.Run(fmt.Sprintf("structured=%t", structured), func(t *testing.T) {
			isolateBrowserConfig(t)
			t.Setenv("TRN_MODEL", "fast")
			t.Setenv("HTTP_PROXY", "http://invalid.invalid:1")
			key := "gemma-4b"
			path := filepath.Join(t.TempDir(), models[key].file)
			var props atomic.Value
			template := "source_lang_code target_lang_code"
			if structured {
				template += ` content["type"]`
			}
			props.Store(map[string]string{"model_path": path, "model_alias": "local-gemma", "chat_template": template})
			var checks, calls atomic.Int32
			var closeAfterProps atomic.Bool
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.Method + " " + r.URL.Path {
				case "GET /props":
					checks.Add(1)
					if closeAfterProps.Load() {
						w.Header().Set("Connection", "close")
					}
					json.NewEncoder(w).Encode(props.Load())
				case "POST /v1/chat/completions":
					calls.Add(1)
					var body struct {
						Model    string
						Messages []struct{ Content any }
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || len(body.Messages) != 1 {
						t.Errorf("invalid completion request: %+v, %v", body, err)
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					_, isArray := body.Messages[0].Content.([]any)
					if isArray != structured || body.Model != "local-gemma" {
						t.Errorf("unexpected completion request: %+v", body)
					}
					fmt.Fprint(w, `{"choices":[{"message":{"content":" 你好 "}}]}`)
				default:
					t.Errorf("unexpected HTTP request: %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()
			t.Setenv("TRN_PORT", server.URL[strings.LastIndex(server.URL, ":")+1:])
			ctx := context.Background()
			capabilities := browserRequest{Op: "capabilities"}
			if got := handleBrowserRequest(ctx, capabilities); !got.OK || got.Model != key || got.Protocol != 1 || got.MaxChars != 700 {
				t.Fatalf("capabilities = %+v", got)
			}
			request := browserRequest{Op: "translate", Text: "Hello", Source: "auto", Target: "zh", Model: key}
			if got := handleBrowserRequest(ctx, request); !got.OK || got.Text != "你好" || got.Model != key {
				t.Fatalf("translation = %+v", got)
			}
			if _, err := os.Stat(configPath()); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("bridge altered config: %v", err)
			}
			if err := writeSelection(configPath(), "gemma-12b"); err != nil {
				t.Fatal(err)
			}
			if got := handleBrowserRequest(ctx, request); got.OK || checks.Load() != 2 {
				t.Fatalf("stale ID reached the server: %+v (checks %d)", got, checks.Load())
			}
			request.Model = "gemma-12b"
			if got := handleBrowserRequest(ctx, request); got.OK {
				t.Fatalf("accepted running 4B server with 12B selected: %+v", got)
			}
			for _, aliasOnly := range []bool{true, false} {
				path := ""
				if !aliasOnly {
					path = "copy-" + models[request.Model].file
				}
				props.Store(map[string]string{"model_path": path, "model_alias": models[request.Model].file, "chat_template": template})
				if got := handleBrowserRequest(ctx, capabilities); got.OK {
					t.Fatalf("accepted unexpected model path %q: %+v", path, got)
				}
			}
			override := filepath.Join(t.TempDir(), "custom.gguf")
			t.Setenv("TRN_MODEL_PATH", override)
			props.Store(map[string]string{"model_path": filepath.Join(t.TempDir(), "custom.gguf"), "chat_template": template})
			if got := handleBrowserRequest(ctx, capabilities); got.OK {
				t.Fatalf("accepted override basename in a different directory: %+v", got)
			}
			props.Store(map[string]string{"model_path": override, "chat_template": "source_lang_code"})
			if got := handleBrowserRequest(ctx, capabilities); got.OK {
				t.Fatalf("accepted override with incompatible template: %+v", got)
			}
			props.Store(map[string]string{"model_path": override, "chat_template": template})
			if got := handleBrowserRequest(ctx, capabilities); !got.OK || got.Model != request.Model {
				t.Fatalf("rejected configured override: %+v", got)
			}
			closeAfterProps.Store(true)
			if got := handleBrowserRequest(ctx, request); got.OK {
				t.Fatalf("accepted completion on another connection: %+v", got)
			}
			request.Text = strings.Repeat("字", 701)
			if got := handleBrowserRequest(ctx, request); got.OK {
				t.Fatalf("accepted oversized text: %+v", got)
			}
			if calls.Load() != 1 {
				t.Fatalf("unexpected inference count %d", calls.Load())
			}
			server.Close()
			if got := handleBrowserRequest(ctx, capabilities); got.OK || !strings.Contains(got.Error, "trn start") {
				t.Fatalf("expected an actionable error with no running server: %+v", got)
			}
		})
	}
}

func TestBrowserBridgeNLLB(t *testing.T) {
	isolateBrowserConfig(t)
	const key = "nllb-600m"
	if err := writeSelection(configPath(), key); err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile(configPath())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if got, err := os.ReadFile(configPath()); err != nil || !bytes.Equal(got, original) {
			t.Errorf("bridge altered config: %v", err)
		}
	})
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer func() {
		server.Close()
		if requests.Load() != 0 {
			t.Errorf("NLLB bridge made %d loopback requests", requests.Load())
		}
	}()
	t.Setenv("TRN_PORT", server.URL[strings.LastIndex(server.URL, ":")+1:])
	ctx := context.Background()
	capabilities := browserRequest{Op: "capabilities"}
	request := browserRequest{Op: "translate", Text: "Hello", Source: "auto", Target: "zh", Model: key}
	for _, req := range []browserRequest{capabilities, request} {
		if got := handleBrowserRequest(ctx, req); got.OK || !strings.Contains(got.Error, "trn download") {
			t.Fatalf("expected missing model error: %+v", got)
		}
	}
	if _, err := os.Stat(cacheRoot()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("bridge altered cache: %v", err)
	}
	request.Model = "nllb-1.3b"
	if got := handleBrowserRequest(ctx, request); got.OK || !strings.Contains(got.Error, "模型已改变") {
		t.Fatalf("expected stale model error: %+v", got)
	}
	request.Model = key

	// Keep the production validation path but substitute small artifacts for the weights.
	model := nllbModels[key]
	t.Cleanup(func() { nllbModels[key] = model })
	fixture := model
	fixture.files = make(map[string]struct {
		size   int64
		sha256 string
	})
	dir := modelPath(key)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal(err)
	}
	for name := range model.files {
		fixture.files[name] = struct {
			size   int64
			sha256 string
		}{int64(len(name)), fmt.Sprintf("%x", sha256.Sum256([]byte(name)))}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(name), 0600); err != nil {
			t.Fatal(err)
		}
	}
	nllbModels[key] = fixture
	t.Run("cached translation and disconnect", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("interpreter fixture uses a POSIX shell")
		}
		python := filepath.Join(t.TempDir(), "fake-python")
		if err := os.WriteFile(python, []byte(`#!/bin/sh
[ "$1" = -c ] || exit 1
if [ "$2" = 'import ctranslate2, sentencepiece' ]; then exit 0; fi
case "$2" in *'ctranslate2.Translator'*) ;; *) exit 2 ;; esac
[ "$3" = "$EXPECTED_NLLB_DIR" ] && [ "$5" = zho_Hans ] || exit 3
if [ "$4" = zho_Hans ]; then
  [ "$(cat)" = Hello ] || exit 3
  printf '你好'
  exit 0
fi
[ "$4" = eng_Latn ] || exit 3
case $(cat) in
  Hello) printf '你好' ;;
  Block) : > "$NLLB_READY"; exec sleep 60 ;;
  *) exit 4 ;;
esac
`), 0700); err != nil {
			t.Fatal(err)
		}
		t.Setenv("TRN_PYTHON", python)
		t.Setenv("EXPECTED_NLLB_DIR", dir)
		if err := run([]string{"--from", "zh", "-t", "zh", "Hello"}); err != nil {
			t.Fatalf("explicit same-language CLI request: %v", err)
		}
		if got := handleBrowserRequest(ctx, capabilities); !got.OK || got.Model != key || got.Protocol != 1 {
			t.Fatalf("capabilities = %+v", got)
		}
		if got := handleBrowserRequest(ctx, request); !got.OK || got.Model != key || got.Text != "你好" {
			t.Fatalf("translation = %+v", got)
		}

		ready := filepath.Join(t.TempDir(), "ready")
		t.Setenv("NLLB_READY", ready)
		in, writer := ioPipe(t)
		var out bytes.Buffer
		done := make(chan error, 1)
		go func() { done <- runBrowserBridge(in, &out) }()
		blocking := request
		blocking.Text = "Block"
		data, err := json.Marshal(blocking)
		if err != nil {
			t.Fatal(err)
		}
		if err := binary.Write(writer, binary.NativeEndian, uint32(len(data))); err != nil {
			t.Fatal(err)
		}
		if _, err := writer.Write(data); err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			if _, err := os.Stat(ready); err == nil {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal("NLLB worker did not start")
			}
			time.Sleep(10 * time.Millisecond)
		}
		writer.Close()
		select {
		case err := <-done:
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("NLLB worker did not stop on native disconnect")
		}
		var reply browserReply
		if out.Len() < 4 || json.Unmarshal(out.Bytes()[4:], &reply) != nil || reply.OK || reply.Error != context.Canceled.Error() {
			t.Fatalf("unexpected reply after disconnect: %+v", reply)
		}
	})
	if err := os.WriteFile(filepath.Join(dir, "model.bin"), []byte("bad bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := handleBrowserRequest(ctx, request); got.OK || !strings.Contains(got.Error, "model.bin") {
		t.Fatalf("accepted a same-size corrupt artifact: %+v", got)
	}
}

func ioPipe(t *testing.T) (*os.File, *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { w.Close(); r.Close() })
	return r, w
}

func TestBrowserFramesRejectMalformedMessages(t *testing.T) {
	for _, data := range []string{`{"op":"capabilities","url":"https://example.com"}`, `{"op":"capabilities"} {}`, `no-json`} {
		var input bytes.Buffer
		binary.Write(&input, binary.NativeEndian, uint32(len(data)))
		input.WriteString(data)
		if _, err := readBrowserMessage(&input); err == nil {
			t.Fatalf("accepted %s", data)
		}
	}
	var input bytes.Buffer
	binary.Write(&input, binary.NativeEndian, uint32(browserMessageLimit+1))
	if _, err := readBrowserMessage(&input); err == nil {
		t.Fatal("accepted oversized frame")
	}
}

func TestBrowserBridgeDoesNotEchoAmbiguousSourceAsTranslation(t *testing.T) {
	isolateBrowserConfig(t)
	t.Setenv("TRN_MODEL", "fast")
	got := handleBrowserRequest(context.Background(), browserRequest{
		Op: "translate", Text: "会議資料", Source: "auto", Target: "zh", Model: "gemma-4b",
	})
	if got.OK || !strings.Contains(got.Error, "手动选择") {
		t.Fatalf("expected a source language hint, got %+v", got)
	}
}
