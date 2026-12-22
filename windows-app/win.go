//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func browsers() (l []string) {
	for _, r := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		if d := os.Getenv(r); d != "" {
			l = append(l, filepath.Join(d, "Microsoft", "Edge", "Application", "msedge.exe"))
		}
	}
	for _, r := range []string{"ProgramFiles", "ProgramFiles(x86)", "LOCALAPPDATA"} {
		if d := os.Getenv(r); d != "" {
			l = append(l, filepath.Join(d, "Google", "Chrome", "Application", "chrome.exe"))
		}
	}
	return
}
func openAny(p string) error {
	return exec.Command("rundll32", "url.dll,FileProtocolHandler", p).Start()
}
func tell(s string) {
	t, _ := syscall.UTF16PtrFromString("B-Side Records")
	m, _ := syscall.UTF16PtrFromString(s)
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), 0x10)
}
