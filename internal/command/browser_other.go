//go:build !windows

package command

import (
	"os/exec"
	"runtime"
)

func openBrowser(rawURL string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", rawURL).Start()
	default:
		return exec.Command("xdg-open", rawURL).Start()
	}
}

func showStartupError(title, message string) {
	// stderr already carries the error message on Unix terminals.
}
