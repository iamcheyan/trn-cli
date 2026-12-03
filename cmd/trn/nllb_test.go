package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNLLBRealModels(t *testing.T) {
	root := os.Getenv("TRN_NLLB_SMOKE_DIR")
	if root == "" {
		t.Skip("set TRN_NLLB_SMOKE_DIR to a directory containing prepared 600M and 1.3B models, and TRN_PYTHON to the runtime interpreter")
	}
	if err := checkNLLBRuntime(); err != nil {
		t.Fatal(err)
	}
	for _, model := range []struct{ key, dir string }{{"nllb-600m", "600M"}, {"nllb-1.3b", "1.3B"}} {
		t.Run(model.key, func(t *testing.T) {
			dir := filepath.Join(root, model.dir)
			if err := ensureNLLB(model.key, dir); err != nil {
				t.Fatal(err)
			}
			input := "Please keep the backup until the migration is confirmed.\r\n\r\nHello!"
			got, err := translateNLLB(model.key, dir, input, "en", "zh")
			if err != nil {
				t.Fatal(err)
			}
			first, second, ok := strings.Cut(got, "\r\n\r\n")
			if !ok || !strings.Contains(first, "备份") || !strings.Contains(first, "迁移") || !strings.Contains(second, "好") {
				t.Fatalf("unexpected translation %q", got)
			}
			t.Logf("%q", got)
		})
	}
}
