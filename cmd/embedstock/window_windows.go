package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"github.com/lxn/win"
	"github.com/wailsapp/go-webview2/pkg/combridge"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"github.com/wailsapp/go-webview2/webviewloader"
	"golang.org/x/sys/windows"
)

// WebView2 and the window procedure belong to the same STA thread.
// Only PostMessage crosses threads, including when /api/quit is used.
type desktop struct {
	hwnd       win.HWND
	url        string
	controller *edge.ICoreWebView2Controller
	view       *edge.ICoreWebView2
	err        error
}

// Create both the frame and WebView2 on a per-monitor aware thread. Otherwise
// Windows scales an already rendered 96 DPI bitmap and text becomes blurry.
func windowDPI() (int32, func(), error) {
	user := windows.NewLazySystemDLL("user32.dll")
	set := user.NewProc("SetThreadDpiAwarenessContext")
	if set.Find() != nil {
		if ok, _, err := user.NewProc("SetProcessDPIAware").Call(); ok == 0 {
			return 0, nil, err
		}
		dc := win.GetDC(0)
		defer win.ReleaseDC(0, dc)
		return int32(win.GetDeviceCaps(dc, win.LOGPIXELSY)), func() {}, nil
	}
	const perMonitorV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	prev, _, err := set.Call(perMonitorV2)
	if prev == 0 {
		prev, _, err = set.Call(^uintptr(2)) // Windows 10 1607 supports V1 only.
		if prev == 0 {
			return 0, nil, err
		}
	}
	dpi, _, _ := user.NewProc("GetDpiForSystem").Call()
	return int32(dpi), func() { set.Call(prev) }, nil
}

func runWindow(ctx context.Context, url string, local *http.ServeMux) error {
	return runNamedWindow(ctx, url, "EmbedStock", local)
}

func runNamedWindow(ctx context.Context, url, class string, local *http.ServeMux) error {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	dpi, restore, err := windowDPI()
	if err != nil {
		return fmt.Errorf("设置显示缩放失败：%w", err)
	}
	defer restore()
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	if hr := win.CoInitializeEx(nil, win.COINIT_APARTMENTTHREADED); hr < 0 {
		return fmt.Errorf("初始化 Windows 窗口失败 (0x%08x)", uint32(hr))
	}
	defer win.CoUninitialize()
	d := &desktop{url: url}
	instance := win.GetModuleHandle(nil)
	name, _ := windows.UTF16PtrFromString(class)
	title, _ := windows.UTF16PtrFromString("EmbedStock")
	wc := win.WNDCLASSEX{HInstance: instance, LpszClassName: name, LpfnWndProc: windows.NewCallback(d.proc)}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if win.RegisterClassEx(&wc) == 0 {
		return errors.New("注册 EmbedStock 窗口失败")
	}
	// UnregisterClassW requires the module that registered the class. The
	// win wrapper omits this argument, leaving the class registered.
	defer func() {
		unregister := windows.NewLazySystemDLL("user32.dll").NewProc("UnregisterClassW")
		if ok, _, err := unregister.Call(uintptr(unsafe.Pointer(name)), uintptr(instance)); ok == 0 {
			log.Printf("UnregisterClassW: %v", err)
		}
	}()
	width, height := win.GetSystemMetrics(win.SM_CXSCREEN), win.GetSystemMetrics(win.SM_CYSCREEN)
	w, h := min(width*9/10, 1440*dpi/96), min(height*9/10, 940*dpi/96)
	// Keep the native sizing and system commands, with a fully client-drawn frame.
	const style = win.WS_POPUP | win.WS_THICKFRAME | win.WS_MINIMIZEBOX | win.WS_MAXIMIZEBOX | win.WS_SYSMENU | win.WS_CLIPCHILDREN
	hwnd := win.CreateWindowEx(0, name, title, style,
		(width-w)/2, (height-h)/2, w, h, 0, 0, instance, nil)
	if hwnd == 0 {
		return errors.New("无法创建 EmbedStock 窗口")
	}
	d.hwnd = hwnd
	defer win.DestroyWindow(hwnd)
	key, detach, err := bindFrame(local, url, func(action uintptr) bool {
		return win.PostMessage(hwnd, frameMessage, action, 0) != 0
	})
	if err != nil {
		return err
	}
	defer detach()
	d.url = url + "/#window=" + key
	defer func() {
		if d.view != nil {
			d.view.Release()
			d.view = nil
		}
		if c := d.controller; c != nil {
			d.controller = nil
			// Releasing our last controller reference closes its WebView.
			c.Release()
		}
	}()
	cancel := context.AfterFunc(ctx, func() { win.PostMessage(hwnd, win.WM_CLOSE, 0, 0) })
	defer cancel()
	win.ShowWindow(hwnd, win.SW_SHOWNORMAL)
	if win.SetTimer(hwnd, 1, 30000, 0) == 0 {
		return errors.New("无法设置窗口启动时限")
	}
	defer win.KillTimer(hwnd, 1)
	err = webviewloader.CreateCoreWebView2EnvironmentWithOptions(d,
		webviewloader.WithUserDataFolder(filepath.Join(cache, "EmbedStock", "WebView2")))
	if err != nil {
		return fmt.Errorf("无法启动 WebView2，请安装或修复 Microsoft Edge WebView2 运行时。\n%w", err)
	}

	var msg win.MSG
	for {
		switch win.GetMessage(&msg, 0, 0, 0) {
		case -1:
			return errors.New("读取窗口消息失败")
		case 0:
			return d.err
		}
		win.TranslateMessage(&msg)
		win.DispatchMessage(&msg)
	}
}

func (d *desktop) fail(err error) {
	if err != nil && d.err == nil {
		d.err = fmt.Errorf("EmbedStock 窗口启动或运行失败：%w", err)
		win.PostQuitMessage(1)
	}
}

func (d *desktop) proc(hwnd win.HWND, msg uint32, wp, lp uintptr) uintptr {
	switch msg {
	case frameMessage:
		d.frameCommand(wp)
		return 0
	case win.WM_NCCALCSIZE:
		return 0
	case win.WM_GETMINMAXINFO:
		info := *(**win.MINMAXINFO)(unsafe.Pointer(&lp))
		dpi := int32(win.GetDpiForWindow(hwnd))
		info.PtMinTrackSize = win.POINT{X: 680 * dpi / 96, Y: 420 * dpi / 96}
		// With no non-client area, maximize to the work area, excluding the taskbar.
		var monitor win.MONITORINFO
		monitor.CbSize = uint32(unsafe.Sizeof(monitor))
		if win.GetMonitorInfo(win.MonitorFromWindow(hwnd, win.MONITOR_DEFAULTTONEAREST), &monitor) {
			work := monitor.RcWork
			info.PtMaxPosition = win.POINT{X: work.Left - monitor.RcMonitor.Left, Y: work.Top - monitor.RcMonitor.Top}
			info.PtMaxSize = win.POINT{X: work.Right - work.Left, Y: work.Bottom - work.Top}
		}
		return 0
	case win.WM_CLOSE:
		win.PostQuitMessage(0)
		return 0
	case win.WM_DPICHANGED:
		// LPARAM is the suggested physical RECT for this monitor, valid
		// only for the duration of this callback. WM_SIZE updates the view.
		r := *(**win.RECT)(unsafe.Pointer(&lp))
		if r != nil {
			win.SetWindowPos(hwnd, 0, r.Left, r.Top, r.Right-r.Left, r.Bottom-r.Top, win.SWP_NOZORDER|win.SWP_NOACTIVATE)
		}
		return 0
	case win.WM_TIMER:
		if wp == 1 && d.controller == nil {
			d.fail(errors.New("WebView2 启动超时，请修复运行时后重试"))
		}
	case win.WM_SIZE:
		if !win.IsIconic(hwnd) {
			d.resize()
			d.sendState()
		}
	case win.WM_MOVE:
		if d.controller != nil {
			d.fail(d.controller.NotifyParentWindowPositionChanged())
		}
	case win.WM_SETFOCUS:
		if d.controller != nil {
			d.controller.MoveFocus(0)
		}
	}
	return win.DefWindowProc(hwnd, msg, wp, lp)
}

func (d *desktop) resize() {
	if d.controller == nil {
		return
	}
	var r win.RECT
	if win.GetClientRect(d.hwnd, &r) {
		d.fail(d.controller.PutBounds(edge.Rect(r)))
	}
}

// edge's controller callback type is private. Expose only the first method
// of ICoreWebView2Environment after IUnknown and let combridge own the callback.
type environmentMethods struct {
	combridge.IUnknownVtbl
	createController edge.ComProc
}
type controllerHandler interface {
	controllerReady(int32, *edge.ICoreWebView2Controller)
}

func init() {
	combridge.RegisterVTable[combridge.IUnknown, controllerHandler](
		"{6c4819f3-c9b7-4260-8127-c9f5bde7f68c}",
		func(this uintptr, hr int32, c *edge.ICoreWebView2Controller) uintptr {
			combridge.Resolve[controllerHandler](this).controllerReady(hr, c)
			return 0
		})
}

func (d *desktop) EnvironmentCompleted(hr webviewloader.HRESULT, env *webviewloader.ICoreWebView2Environment) webviewloader.HRESULT {
	if hr < 0 || env == nil {
		d.fail(fmt.Errorf("创建 WebView2 环境失败 (0x%08x)", uint32(hr)))
		return 0
	}
	cb := combridge.New[controllerHandler](d)
	defer cb.Close()
	methods := *(**environmentMethods)(unsafe.Pointer(env))
	result, _, _ := methods.createController.Call(uintptr(unsafe.Pointer(env)), uintptr(d.hwnd), cb.Ref())
	if int32(result) < 0 {
		d.fail(fmt.Errorf("创建 WebView2 控件失败 (0x%08x)", uint32(result)))
	}
	return 0
}

func (d *desktop) controllerReady(hr int32, c *edge.ICoreWebView2Controller) {
	if hr < 0 || c == nil {
		d.fail(fmt.Errorf("初始化 WebView2 控件失败 (0x%08x)", uint32(hr)))
		return
	}
	c.AddRef()
	d.controller = c
	win.KillTimer(d.hwnd, 1)
	d.resize()
	view, err := c.GetCoreWebView2()
	if err != nil {
		d.fail(err)
		return
	}
	d.view = view
	d.fail(view.Navigate(d.url))
}
