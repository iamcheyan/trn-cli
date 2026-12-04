package main

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNLLBRuntimeAutoPrepareAndReuse(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX test fixture")
	}
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("TRN_PYTHON", "")
	bin := t.TempDir()
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	fixture := `#!/bin/sh
[ "$1" = -m ] && [ "$2" = venv ] || exit 2
mkdir -p "$3/bin"
cat > "$3/bin/python" <<'PY'
#!/bin/sh
if [ "$1" = -m ] && [ "$2" = pip ]; then
  [ "$3" = install ] && [ "$4" = 'ctranslate2==4.9.1' ] && [ "$5" = 'sentencepiece==0.2.1' ] || exit 3
  touch "$(dirname "$0")/installed"
  exit 0
fi
[ "$1" = -c ] && [ "$2" = 'import ctranslate2, sentencepiece' ] && [ -f "$(dirname "$0")/installed" ]
PY
chmod +x "$3/bin/python"
`
	if err := os.WriteFile(filepath.Join(bin, "python3"), []byte(fixture), 0700); err != nil {
		t.Fatal(err)
	}
	if err := ensureNLLBRuntime(context.Background()); err != nil {
		t.Fatal(err)
	}
	if err := checkNLLBRuntime(); err != nil {
		t.Fatal(err)
	}
	if got := nllbPython(); got != managedNLLBPython() {
		t.Fatalf("python = %q", got)
	}
	if err := os.Remove(filepath.Join(bin, "python3")); err != nil {
		t.Fatal(err)
	}
	if err := ensureNLLBRuntime(context.Background()); err != nil {
		t.Fatalf("reuse without system Python: %v", err)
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
		t.Fatalf("managed environment was created: %v", err)
	}
}
