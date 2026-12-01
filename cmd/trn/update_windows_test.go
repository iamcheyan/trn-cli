package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestReplaceRunningWindowsImage(t *testing.T) {
	if stage := os.Getenv("TRN_TEST_UPDATE_STAGE"); stage != "" {
		path, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		if _, err := replaceUpdate(path, filepath.Join(stage, "trn.exe"), stage); err != nil {
			t.Fatal(err)
		}
		return
	}
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	installed := filepath.Join(dir, "trn.exe")
	stage, err := os.MkdirTemp(dir, "stage-")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, data, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "trn.exe"), []byte("replacement"), 0700); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(installed, "-test.run=^TestReplaceRunningWindowsImage$")
	cmd.Env = append(os.Environ(), "TRN_TEST_UPDATE_STAGE="+stage)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("running executable could not update: %v\n%s", err, out)
	}
	if got, err := os.ReadFile(installed); err != nil || string(got) != "replacement" {
		t.Fatalf("replacement not installed: %v", err)
	}
	if info, err := os.Stat(filepath.Join(stage, "trn-old.exe")); err != nil || info.Size() != int64(len(data)) {
		t.Fatalf("old executable not retained: %v", err)
	}
}
