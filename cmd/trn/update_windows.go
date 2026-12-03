package main

import (
	"errors"
	"os"
	"path/filepath"
)

func replaceUpdate(path, candidate, stage string) (string, error) {
	// Windows permits renaming a running image, but not overwriting it.
	backup := filepath.Join(stage, "trn-old.exe")
	if err := os.Rename(path, backup); err != nil {
		return "", err
	}
	if err := os.Rename(candidate, path); err != nil {
		if rollback := os.Rename(backup, path); rollback != nil {
			return backup, errors.Join(err, uiError(
				"无法还原旧程序，备份位于 %s：%w",
				"旧バージョンのプログラムを復元できません。バックアップの場所：%s：%w",
				"Could not restore the old program. Backup location: %s: %w", backup, rollback))
		}
		return "", err
	}
	return backup, nil
}
