package main

import (
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSwitchPersistsOnlyAfterPreparation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "trn", "config.json")
	t.Setenv("TRN_MODEL", "quality")
	if key, err := readSelection(path); err != nil || key != "gemma-12b" {
		t.Fatalf("legacy env selection = %q, %v", key, err)
	}
	if err := switchModel(path, "gemma-4b", func(string) error { return fmt.Errorf("download interrupted") }); err == nil {
		t.Fatal("switch succeeded without a model")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("failed switch changed config: %v", err)
	}
	if err := switchModel(path, "gemma-4b", func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := switchModel(path, "nllb-600m", func(string) error { return fmt.Errorf("bad checksum") }); err == nil {
		t.Fatal("switch succeeded without a model")
	}
	if key, err := readSelection(path); err != nil || key != "gemma-4b" {
		t.Fatalf("saved selection = %q, %v", key, err)
	}
}

func TestReadLegacySelection(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"model":"quality"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if key, err := readSelection(path); err != nil || key != "gemma-12b" {
		t.Fatalf("legacy config = %q, %v", key, err)
	}
}

func TestModelPicker(t *testing.T) {
	for _, in := range []string{"4\n", "nllb-1.3b\n"} {
		if key, err := pickModel(strings.NewReader(in), "gemma-4b"); err != nil || key != "nllb-1.3b" {
			t.Fatalf("pickModel = %q, %v", key, err)
		}
	}
	if _, err := pickModel(strings.NewReader("not-a-model\n"), "gemma-4b"); err == nil {
		t.Fatal("invalid selection accepted")
	}
}

func TestVerifiedDownloadRetainsShortResponseAndResumes(t *testing.T) {
	content := "model fixture"
	destination := filepath.Join(t.TempDir(), "model.bin")
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			fmt.Fprint(w, content[:5])
			return
		}
		if r.Header.Get("Range") != "bytes=5-" {
			t.Errorf("got Range %q", r.Header.Get("Range"))
		}
		w.Header().Set("Content-Range", "bytes 5-12/13")
		w.WriteHeader(http.StatusPartialContent)
		fmt.Fprint(w, content[5:])
	}))
	defer srv.Close()
	sha := fmt.Sprintf("%x", sha256.Sum256([]byte(content)))
	if err := downloadVerified(srv.URL, destination, int64(len(content)), sha); err == nil {
		t.Fatal("incomplete download succeeded")
	}
	if _, err := os.Stat(destination); !os.IsNotExist(err) {
		t.Fatalf("download published unverified weight: %v", err)
	}
	if err := downloadVerified(srv.URL, destination, int64(len(content)), sha); err != nil {
		t.Fatal(err)
	}
	if calls != 2 || !fileMatches(destination, int64(len(content)), sha) {
		t.Fatal("download did not resume correctly")
	}
}

func TestRemovedFlagsAreRejectedInAllCommands(t *testing.T) {
	for _, args := range [][]string{{"-fast"}, {"--quality"}, {"download", "--quality"}, {"remove", "-fast"}, {"start", "--quality"}} {
		if err := run(args); err == nil {
			t.Errorf("run(%q) accepted a retired flag", args)
		}
	}
}
