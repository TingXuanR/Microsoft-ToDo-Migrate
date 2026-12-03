//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func openBrowser(rawURL string) error {
	bin := "xdg-open"
	if runtime.GOOS == "darwin" {
		bin = "open"
	}
	return exec.Command(bin, rawURL).Start()
}
