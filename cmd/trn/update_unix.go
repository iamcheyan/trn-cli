//go:build !windows

package main

import "os"

func replaceUpdate(path, candidate, _ string) (string, error) {
	return "", os.Rename(candidate, path)
}
