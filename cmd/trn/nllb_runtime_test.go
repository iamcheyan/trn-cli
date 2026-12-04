package main

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNLLBRuntimeAutoPrepareWithoutSystemPython(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses a POSIX shell interpreter")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TRN_PYTHON", "")
	t.Setenv("PATH", "")
	key := runtime.GOOS + "/" + runtime.GOARCH
	original, ok := pythonRuntimeAssets[key]
	if !ok {
		t.Skip("no standalone runtime asset for this platform")
	}
	defer func() { pythonRuntimeAssets[key] = original }()

	var archive bytes.Buffer
	gz := gzip.NewWriter(&archive)
	tarWriter := tar.NewWriter(gz)
	python := `#!/bin/sh
if [ "$1" = -m ] && [ "$2" = pip ]; then
  [ "$3" = install ] && [ "$4" = --disable-pip-version-check ] && [ "$5" = ctranslate2==4.9.1 ] && [ "$6" = sentencepiece==0.2.1 ] || exit 3
  exit 0
fi
[ "$1" = -c ] && [ "$2" = 'import ctranslate2, sentencepiece' ]
`
	header := &tar.Header{Name: original.python, Mode: 0755, Size: int64(len(python)), Typeflag: tar.TypeReg}
	if err := tarWriter.WriteHeader(header); err != nil {
		t.Fatal(err)
	}
	if _, err := tarWriter.Write([]byte(python)); err != nil {
		t.Fatal(err)
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(archive.Bytes()) }))
	defer server.Close()
	digest := sha256.Sum256(archive.Bytes())
	pythonRuntimeAssets[key] = pythonRuntimeAsset{url: server.URL, sha256: fmt.Sprintf("%x", digest), size: int64(archive.Len()), python: original.python}

	if err := ensureNLLBRuntime(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := checkNLLBRuntime(); err != nil {
		t.Fatal(err)
	}
	if got := nllbPython(); got != managedNLLBPython() {
		t.Fatalf("python = %q", got)
	}
	if err := ensureNLLBRuntime(context.Background()); err != nil {
		t.Fatalf("reuse failed: %v", err)
	}
}

func TestNLLBStandaloneRuntimeRealSmoke(t *testing.T) {
	if os.Getenv("TRN_NLLB_RUNTIME_SMOKE") != "1" {
		t.Skip("set TRN_NLLB_RUNTIME_SMOKE=1 to download and verify the pinned runtime and wheels")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TRN_PYTHON", "")
	if err := ensureNLLBRuntime(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := checkNLLBRuntime(); err != nil {
		t.Fatal(err)
	}
}

func TestNLLBExplicitPythonIsNotModified(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TRN_PYTHON", filepath.Join(t.TempDir(), "missing-python"))
	err := ensureNLLBRuntime(context.Background())
	if err == nil || !strings.Contains(err.Error(), "TRN_PYTHON") {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := os.Stat(nllbRuntimeDir()); !os.IsNotExist(err) {
		t.Fatalf("managed runtime was created: %v", err)
	}
}
