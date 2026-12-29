//go:build windows

package main

import (
	"log"
	"os"

	"golang.org/x/sys/windows"
)

// x/sys does not wrap AttachConsole; ATTACH_PARENT_PROCESS is (DWORD)-1.
var attachParent = windows.NewLazySystemDLL("kernel32.dll").NewProc("AttachConsole")

func attachParentConsole() error {
	if r, _, err := attachParent.Call(^uintptr(0)); r == 0 {
		return err
	}
	return nil
}

// attachConsole reports whether log output has somewhere to go. Windows
// builds are GUI-subsystem programs, so a double-click creates no console
// window. Launched from a terminal, the program attaches to that terminal
// instead, which keeps output and Ctrl+C. Redirected output is kept as is.
func attachConsole() bool {
	if h, err := windows.GetStdHandle(windows.STD_ERROR_HANDLE); err == nil {
		if t, err := windows.GetFileType(h); err == nil && (t == windows.FILE_TYPE_DISK || t == windows.FILE_TYPE_PIPE) {
			return true
		}
	}
	if err := attachParentConsole(); err != nil {
		return false
	}
	out, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0)
	if err != nil {
		return false
	}
	os.Stdout, os.Stderr = out, out
	log.SetOutput(out)
	return true
}
