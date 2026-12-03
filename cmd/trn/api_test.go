package main

import (
	"bytes"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// apiTestServer serves a fake inference backend and returns a handler wired to it.
func apiTestServer(t *testing.T, key string, answer string) http.Handler {
	t.Helper()
	backend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []any{map[string]any{"message": map[string]string{"content": answer}}},
		})
	}))
	t.Cleanup(backend.Close)
	t.Setenv("TRN_LLAMA_PORT", strings.TrimPrefix(backend.URL, "http://")[len(host)+1:])
	return apiServer{key: key}.handler()
}

func call(t *testing.T, handler http.Handler, method, path string, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	for name, value := range headers {
		req.Header.Set(name, value)
	}
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, req)
	return recorder
}

func TestAPICapabilitiesAndTranslate(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	handler := apiTestServer(t, "gemma-4b", "早上好。")

	recorder := call(t, handler, http.MethodGet, "/capabilities", "", map[string]string{
		"Origin": "chrome-extension://abcdefghijklmnop",
	})
	if recorder.Code != http.StatusOK {
		t.Fatalf("capabilities status %d: %s", recorder.Code, recorder.Body)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "chrome-extension://abcdefghijklmnop" {
		t.Fatalf("missing CORS origin echo: %q", got)
	}
	var caps map[string]any
	if err := json.Unmarshal(recorder.Body.Bytes(), &caps); err != nil {
		t.Fatal(err)
	}
	if caps["protocol"] != float64(apiProtocol) || caps["model"] != "gemma-4b" || caps["service"] != "http" ||
		caps["maxChars"] != float64(apiMaxChars) {
		t.Fatalf("unexpected capabilities: %v", caps)
	}

	recorder = call(t, handler, http.MethodPost, "/translate",
		`{"text":"Good morning.","source_lang":"en","target_lang":"zh"}`, nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("translate status %d: %s", recorder.Code, recorder.Body)
	}
	var result map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["translation"] != "早上好。" || result["model"] != "gemma-4b" {
		t.Fatalf("unexpected translation: %v", result)
	}
}

func TestAPIRejectsOtherOriginsAndInvalidRequests(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	handler := apiTestServer(t, "gemma-4b", "译文")

	cases := []struct {
		name, method, path, body string
		headers                  map[string]string
		want                     int
	}{
		{"web page origin", http.MethodPost, "/translate", `{"text":"hi","target_lang":"zh"}`,
			map[string]string{"Origin": "https://example.com"}, http.StatusForbidden},
		{"preflight from extension", http.MethodOptions, "/translate", "",
			map[string]string{"Origin": "moz-extension://1234-5678", "Access-Control-Request-Method": "POST"}, http.StatusNoContent},
		{"wrong method", http.MethodGet, "/translate", "", nil, http.StatusMethodNotAllowed},
		{"not JSON", http.MethodPost, "/translate", "text", nil, http.StatusBadRequest},
		{"unknown field", http.MethodPost, "/translate", `{"text":"hi","target_lang":"zh","url":"https://example.com"}`, nil, http.StatusBadRequest},
		{"empty text", http.MethodPost, "/translate", `{"text":"  ","target_lang":"zh"}`, nil, http.StatusBadRequest},
		{"missing target", http.MethodPost, "/translate", `{"text":"hi","target_lang":""}`, nil, http.StatusBadRequest},
		{"bad source", http.MethodPost, "/translate", `{"text":"hi","source_lang":"fr","target_lang":"zh"}`, nil, http.StatusBadRequest},
		{"too long", http.MethodPost, "/translate", `{"text":"` + strings.Repeat("字", apiMaxChars+1) + `","target_lang":"en"}`, nil,
			http.StatusRequestEntityTooLarge},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := call(t, handler, testCase.method, testCase.path, testCase.body, testCase.headers)
			if recorder.Code != testCase.want {
				t.Fatalf("status %d, want %d: %s", recorder.Code, testCase.want, recorder.Body)
			}
		})
	}
}

func TestAPIPreflightAllowsExtensionHeaders(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	handler := apiTestServer(t, "gemma-4b", "译文")
	recorder := call(t, handler, http.MethodOptions, "/translate", "", map[string]string{
		"Origin": "chrome-extension://aaaa", "Access-Control-Request-Method": "POST",
	})
	if recorder.Code != http.StatusNoContent {
		t.Fatalf("preflight status %d", recorder.Code)
	}
	for header, want := range map[string]string{
		"Access-Control-Allow-Origin":  "chrome-extension://aaaa",
		"Access-Control-Allow-Methods": "GET, POST, OPTIONS",
		"Access-Control-Allow-Headers": "Content-Type",
	} {
		if got := recorder.Header().Get(header); got != want {
			t.Errorf("%s = %q, want %q", header, got, want)
		}
	}
}

func TestAPISameLanguageReturnsInput(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	handler := apiTestServer(t, "gemma-4b", "不应被使用")
	recorder := call(t, handler, http.MethodPost, "/translate",
		`{"text":"会議資料","source_lang":"ja","target_lang":"ja"}`, nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d: %s", recorder.Code, recorder.Body)
	}
	var result map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["translation"] != "会議資料" {
		t.Fatalf("same-language input was changed: %v", result)
	}
}

func TestAPINLLBUsesLocalWeightsWithoutBackend(t *testing.T) {
	dir := stageNLLBFixture(t, "nllb-600m")
	python := writeFakeNLLBPython(t, dir)
	t.Setenv("TRN_PYTHON", python)
	if err := writeSelection(configPath(), "nllb-600m"); err != nil {
		t.Fatal(err)
	}
	handler := apiServer{key: "nllb-600m"}.handler()
	recorder := call(t, handler, http.MethodPost, "/translate",
		`{"text":"Good morning.","source_lang":"en","target_lang":"zh"}`, nil)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d: %s", recorder.Code, recorder.Body)
	}
	var result map[string]string
	if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result["translation"] != "你好" || result["model"] != "nllb-600m" {
		t.Fatalf("unexpected NLLB result: %v", result)
	}
}

func TestListenAPIFallsBackWhenPreferredPortIsBusy(t *testing.T) {
	busy, err := listenAPI(apiListenPort())
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	busyPort := busy.Addr().(*net.TCPAddr).Port

	listener, err := listenAPI(busyPort)
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	if got := listener.Addr().(*net.TCPAddr).Port; got == busyPort {
		t.Fatal("fallback reused the busy port")
	}
}

// writeFakeNLLBPython stands in for a CTranslate2 environment so the API path
// can be tested without the Python dependencies or the real weights.
func writeFakeNLLBPython(t *testing.T, dir string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("interpreter fixture uses a POSIX shell")
	}
	path := filepath.Join(t.TempDir(), "fake-python")
	script := `#!/bin/sh
[ "$1" = -c ] || exit 1
if [ "$2" = 'import ctranslate2, sentencepiece' ]; then exit 0; fi
case "$2" in *'ctranslate2.Translator'*) ;; *) exit 2 ;; esac
[ "$3" = "$EXPECTED_NLLB_DIR" ] || exit 3
[ "$(cat)" = "Good morning." ] || exit 4
printf '你好'
`
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("EXPECTED_NLLB_DIR", dir)
	return path
}
