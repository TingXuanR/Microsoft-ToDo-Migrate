//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func openBrowser(rawURL string) error {
	if runtime.GOOS == "darwin" {
		return exec.Command("/usr/bin/open", rawURL).Run()
	}
	return exec.Command("xdg-open", rawURL).Start()
}
