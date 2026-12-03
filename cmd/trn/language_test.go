package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectSourceLanguage(t *testing.T) {
	for _, sample := range []struct{ text, want string }{
		{"今天开会", "zh"},
		{"今天天气很好，我们出去吧。", "zh"},
		{"北京・上海・广州", "zh"},
		{"北京･上海", "zh"},
		{"你好ー～！", "zh"},
		{"請問：明天幾點開會？", "zh"},
		{"「中文」：𠮷，API", "zh"},
		{"先更新 API，再重启服务。", "zh"},
		{"客户名单（A・B）。", "zh"},
		{"《数据报告》\n读取成功。", "zh"},
		{"会議は明日です。", "ja"},
		{"東京・大阪へ行きます。", "ja"},
		{"ｺｰﾋｰをください！", "ja"},
		{"ｺｰﾋｰ", "ja"},
		{"ㇰ", "ja"},
		{"は\u3099い", "ja"},
		{"Hello, world!", "en"},
		{"Hello・worldー！", "en"},
		{"Ｈｅｌｌｏ！", "en"},
		{"Été", "en"},
		{"Cafe\u0301", "en"},
		{"[123] _^`\\", "zh"},
		{"「」・ー、。… 👋", "zh"},
		{"ｰﾞﾟ\u3099\u309aゝヽ", "zh"},
		{"123.45", "zh"},
		{"会議資料", "zh"}, // Han-only input is ambiguous; explicit --from ja overrides this default.
	} {
		t.Run(sample.text, func(t *testing.T) {
			if got := detect(sample.text); got != sample.want {
				t.Errorf("detect(%q) = %s, want %s", sample.text, got, sample.want)
			}
		})
	}
}

func TestCommonPunctuationDoesNotChangeDetectedLanguage(t *testing.T) {
	for _, text := range []string{"请确认数据", "確認してください", "Please check", "𠮷 API"} {
		want := detect(text)
		for _, punctuation := range []rune("、。・･ーｰ；：，？！「」『』（）【】《》…—～[]_`^゛゜\u3099\u309aゝヽ") {
			marked := string(punctuation) + text + string(punctuation)
			if got := detect(marked); got != want {
				t.Errorf("%U changes %q from %s to %s", punctuation, text, want, got)
			}
		}
	}
}

func TestCLIUsesDetectedSourceAndHonorsExplicitSource(t *testing.T) {
	t.Setenv("LC_ALL", "zh_CN.UTF-8")
	requests := make(chan completionRequest, 5)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/health":
			w.WriteHeader(http.StatusOK)
		case "/v1/chat/completions":
			var request completionRequest
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				http.Error(w, "invalid request", http.StatusBadRequest)
				return
			}
			requests <- request
			if request.ChatTemplateKwargs["target_lang_code"] == "ja" {
				_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"会議です。"}}]}`))
				return
			}
			_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"test translation"}}]}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	addr, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TRN_PORT", addr.Port())
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("TRN_MODEL", "fast")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("TRN_LLAMA_SERVER", self)
	if err := os.MkdirAll(cacheRoot(), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(cacheRoot(), "server.profile"), []byte("fast"), 0600); err != nil {
		t.Fatal(err)
	}

	for _, sample := range []struct {
		text, source, target string
		args                 []string
	}{
		{"北京・上海", "zh", "ja", nil},
		{"Hello・world!", "en", "zh", nil},
		{"ｺｰﾋｰ", "ja", "en", nil},
		{"会議資料", "ja", "zh", []string{"--from", "ja"}},
		{"Hello", "zh", "zh", []string{"--from", "zh"}},
	} {
		t.Run(sample.text, func(t *testing.T) {
			args := append([]string{"-t", sample.target, "--no-kana"}, sample.args...)
			if err := run(append(args, sample.text)); err != nil {
				t.Fatal(err)
			}
			select {
			case request := <-requests:
				if got := request.ChatTemplateKwargs["source_lang_code"]; got != sample.source {
					t.Errorf("source sent to model: %s, want %s", got, sample.source)
				}
				if got := request.ChatTemplateKwargs["target_lang_code"]; got != sample.target {
					t.Errorf("target sent to model: %s, want %s", got, sample.target)
				}
				if got := request.Messages[0].Content; got != sample.text {
					t.Errorf("model input = %q, want original %q", got, sample.text)
				}
			default:
				t.Fatal("no translation request received")
			}
		})
	}
	if err := setCLISetting(settingsPath(), "target", "ja"); err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		name, kana, wantOut, wantErr, wantTarget string
		args                                     []string
	}{
		{"default target and kana on", "on", "会議（かいぎ）です。\n", "", "ja", []string{"--from", "zh", "开会"}},
		{"explicit target and kana on", "on", "test translation\n", "日语原文：\n会議（かいぎ）です。\n", "zh", []string{"--from", "ja", "-t", "zh", "会議です。"}},
		{"kana off for Japanese output", "off", "会議です。\n", "", "ja", []string{"--from", "zh", "开会"}},
		{"kana off for Japanese input", "off", "test translation\n", "", "zh", []string{"--from", "ja", "-t", "zh", "会議です。"}},
		{"one-shot override", "on", "test translation\n", "", "zh", []string{"--from", "ja", "-t", "zh", "--no-kana", "会議です。"}},
	} {
		t.Run(sample.name, func(t *testing.T) {
			if err := setCLISetting(settingsPath(), "kana", sample.kana); err != nil {
				t.Fatal(err)
			}
			stdout, stderr := captureTranslation(t, sample.args)
			if stdout != sample.wantOut || stderr != sample.wantErr {
				t.Errorf("stdout = %q, stderr = %q", stdout, stderr)
			}
			select {
			case request := <-requests:
				if got := request.ChatTemplateKwargs["target_lang_code"]; got != sample.wantTarget {
					t.Errorf("target sent to model = %q, want %q", got, sample.wantTarget)
				}
				if got := request.Messages[0].Content; got != sample.args[len(sample.args)-1] {
					t.Errorf("model input was changed: %q", got)
				}
			default:
				t.Fatal("no translation request received")
			}
		})
	}
}

func captureTranslation(t *testing.T, args []string) (string, string) {
	t.Helper()
	dir := t.TempDir()
	openOutput := func(name string) *os.File {
		file, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { file.Close() })
		return file
	}
	stdout, stderr := openOutput("stdout"), openOutput("stderr")
	prevOut, prevErr := os.Stdout, os.Stderr
	os.Stdout, os.Stderr = stdout, stderr
	defer func() { os.Stdout, os.Stderr = prevOut, prevErr }()
	if err := run(args); err != nil {
		t.Fatal(err)
	}
	read := func(file *os.File) string {
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(file)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}
	return read(stdout), read(stderr)
}

func TestCLIAmbiguousSourceAsksForExplicitLanguage(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	err := run([]string{"-t", "zh", "会議資料"})
	if err == nil || !strings.Contains(err.Error(), "--from ja") {
		t.Fatalf("expected a source language hint, got %v", err)
	}
}
