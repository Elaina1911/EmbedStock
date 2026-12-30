package main

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unsafe"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

// Scope the launch and window lookup to one portable executable on this
// Windows session. Copies in other directories may own unrelated inventory.
func instanceClass(exe string) string {
	path := strings.ToUpper(filepath.Clean(exe))
	return fmt.Sprintf("EmbedStock.%x", sha256.Sum256([]byte(path)))
}

func launchPortable(start func(desktopWindow) error) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	class := instanceClass(exe)
	name, _ := windows.UTF16PtrFromString(`Local\` + class)
	// The object's lifetime covers startup, including any migration dialog.
	// No thread owns the mutex. Windows also drops the handle on process exit.
	handle, err := windows.CreateMutex(nil, false, name)
	if handle == 0 {
		return fmt.Errorf("无法检查 EmbedStock 是否正在运行：%w", err)
	}
	defer windows.CloseHandle(handle)
	if err == windows.ERROR_ALREADY_EXISTS {
		activateWindow(class)
		return nil
	}
	return start(func(ctx context.Context, url string, local *http.ServeMux) error {
		return runNamedWindow(ctx, url, class, local)
	})
}

func activateWindow(class string) {
	name, _ := windows.UTF16PtrFromString(class)
	hwnd := win.FindWindow(name, nil)
	if hwnd == 0 {
		// A concurrent first launch will show its own window when ready.
		return
	}
	if win.IsIconic(hwnd) {
		show := uintptr(win.SW_RESTORE)
		var placement win.WINDOWPLACEMENT
		placement.Length = uint32(unsafe.Sizeof(placement))
		if win.GetWindowPlacement(hwnd, &placement) && placement.Flags&win.WPF_RESTORETOMAXIMIZED != 0 {
			show = win.SW_SHOWMAXIMIZED
		}
		// Avoid blocking the new process on a busy window's UI thread.
		windows.NewLazySystemDLL("user32.dll").NewProc("ShowWindowAsync").Call(uintptr(hwnd), show)
	}
	win.SetForegroundWindow(hwnd)
}
