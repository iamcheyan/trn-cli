package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func updateArchive(t *testing.T, platform, name string, contents []byte) []byte {
	t.Helper()
	var b bytes.Buffer
	if platform == "windows" {
		w := zip.NewWriter(&b)
		f, err := w.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := f.Write(contents); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		gz := gzip.NewWriter(&b)
		w := tar.NewWriter(gz)
		if err := w.WriteHeader(&tar.Header{Name: name, Mode: 0600, Size: int64(len(contents))}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(contents); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return b.Bytes()
}

func TestSelectNewestVersionedRelease(t *testing.T) {
	releases := []updateRelease{{Tag: "v0.3.9-go"}, {Tag: "v0.3.10-go"}, {Tag: "v0.3.10"}, {Tag: "go-rewrite-f123"}, {Tag: "v9.0.0", Draft: true}, {Tag: "v0.3.8-go"}}
	for _, tt := range []struct{ current, want string }{{"0.3.2-go", "v0.3.10"}, {"0.3.9", "v0.3.10"}, {"0.3.10-go", ""}, {"0.3.10", ""}, {"0.4.0-go", ""}} {
		r, err := newestRelease(tt.current, releases)
		if err != nil || r.Tag != tt.want {
			t.Fatalf("current %q: got %q, %v", tt.current, r.Tag, err)
		}
	}
	if _, err := newestRelease("dev", releases); err == nil {
		t.Fatal("accepted unversioned build")
	}
}

func TestRunUpdateHelp(t *testing.T) {
	if err := run([]string{"update", "--help"}); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"update", "ignored"}); err == nil {
		t.Fatal("accepted unexpected argument")
	}
}

func TestUpdateLocalizedErrors(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	for _, tt := range []struct {
		locale, usage, invalidPackage string
	}{
		{"zh_CN.UTF-8", "用法：", "安装包无效"},
		{"ja_JP.UTF-8", "使い方：", "パッケージが無効です"},
		{"en_US.UTF-8", "Usage: ", "Invalid package"},
	} {
		t.Run(tt.locale, func(t *testing.T) {
			t.Setenv("LC_ALL", tt.locale)
			if err := runUpdate([]string{"ignored"}); err == nil || err.Error() != tt.usage+"trn update [--check]" {
				t.Fatalf("unexpected usage error: %v", err)
			}
			err := stageUpdate(filepath.Join(t.TempDir(), "trn"), "trn", "linux", nil, 0700)
			if !errors.Is(err, io.EOF) || !strings.HasPrefix(err.Error(), tt.invalidPackage) {
				t.Fatalf("expected localized package error wrapping io.EOF, got %v", err)
			}
		})
	}
}

func TestDownloadAndReplaceUpdate(t *testing.T) {
	for _, scenario := range []string{"install", "versioned-install", "bridge-install", "check", "up-to-date", "bad-checksum", "missing-asset", "unexpected-entry"} {
		t.Run(scenario, func(t *testing.T) {
			platform, arch := runtime.GOOS, runtime.GOARCH
			pkg, sum, exe, err := updateNames(platform, arch)
			if err != nil {
				t.Fatal(err)
			}
			tag := "v0.3.11-go"
			if scenario == "versioned-install" || scenario == "bridge-install" {
				pkg = strings.Replace(pkg, "trn-", "trn-0.3.11-", 1)
				sum = strings.Replace(sum, "trn-", "trn-0.3.11-", 1)
			}
			if scenario == "versioned-install" {
				tag = "v0.3.11"
			}
			installPath := filepath.Join(t.TempDir(), exe)
			if err := os.WriteFile(installPath, []byte("old"), 0700); err != nil {
				t.Fatal(err)
			}
			entry := exe
			if scenario == "unexpected-entry" {
				entry = "../" + exe
			}
			data := updateArchive(t, platform, entry, []byte("replacement"))
			checksum := fmt.Sprintf("%x  %s\n", sha256.Sum256(data), pkg)
			if scenario == "bad-checksum" {
				checksum = strings.Repeat("0", 64) + "  " + pkg + "\n"
			}
			seen := []string{}
			srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				seen = append(seen, r.URL.Path)
				switch r.URL.Path {
				case "/releases":
					assets := []updateAsset{{Name: pkg, Size: int64(len(data))}, {Name: sum, Size: int64(len(checksum))}}
					if scenario == "missing-asset" {
						assets = assets[:1]
					}
					_ = json.NewEncoder(w).Encode([]updateRelease{{Tag: tag, Assets: assets}})
				case "/download/" + tag + "/" + pkg:
					_, _ = w.Write(data)
				case "/download/" + tag + "/" + sum:
					_, _ = fmt.Fprint(w, checksum)
				default:
					http.NotFound(w, r)
				}
			}))
			defer srv.Close()
			current := "0.3.2-go"
			if scenario == "up-to-date" {
				current = "0.3.11-go"
			}
			var out bytes.Buffer
			u := updater{client: srv.Client(), listURL: srv.URL + "/releases", downloadURL: srv.URL + "/download/", platform: platform, arch: arch, out: &out}
			err = u.run(current, scenario == "check", func() (string, error) { return installPath, nil })
			fail := scenario == "bad-checksum" || scenario == "missing-asset" || scenario == "unexpected-entry"
			if (err != nil) != fail {
				t.Fatalf("unexpected result: %v", err)
			}
			got, err := os.ReadFile(installPath)
			if err != nil {
				t.Fatal(err)
			}
			want := "old"
			installed := strings.HasSuffix(scenario, "install")
			if installed {
				want = "replacement"
				if !strings.Contains(out.String(), "0.3.11") {
					t.Fatal(out.String())
				}
			}
			if string(got) != want {
				t.Fatalf("file content=%q, want %q", got, want)
			}
			if installed && platform != "windows" {
				st, err := os.Stat(installPath)
				if err != nil {
					t.Fatal(err)
				}
				if st.Mode().Perm() != 0700 {
					t.Fatalf("mode = %v, want 0700", st.Mode())
				}
			}
			if (scenario == "check" || scenario == "up-to-date" || scenario == "missing-asset") && len(seen) != 1 {
				t.Fatalf("unexpected download: %v", seen)
			}
		})
	}
}
