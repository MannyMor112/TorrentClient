//go:build windows

package command

import (
	"os/exec"
	"syscall"
	"unsafe"
)

func openBrowser(rawURL string) error {
	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", rawURL)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err == nil {
		return nil
	}
	fallback := exec.Command("cmd", "/c", "start", "", rawURL)
	fallback.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return fallback.Start()
}

func showStartupError(title, message string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	msgBox := user32.NewProc("MessageBoxW")
	titlePtr, err1 := syscall.UTF16PtrFromString(title)
	msgPtr, err2 := syscall.UTF16PtrFromString(message)
	if err1 != nil || err2 != nil {
		return
	}
	const mbOKIconError = 0x00000010
	_, _, _ = msgBox.Call(0, uintptr(unsafe.Pointer(msgPtr)), uintptr(unsafe.Pointer(titlePtr)), mbOKIconError)
}
