//go:build !windows

package main

import "os"

func enableTerminalOutput(_ *os.File) (func(), error) {
	return func() {}, nil
}
