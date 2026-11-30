//go:build darwin

package main

import "os/exec"

func setDetached(cmd *exec.Cmd) {}
