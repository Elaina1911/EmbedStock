package main

import (
	"log"
	"strings"
	"unsafe"

	"github.com/lxn/win"
	"github.com/wailsapp/go-webview2/pkg/combridge"
	"github.com/wailsapp/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

// ICoreWebView2::add_WebMessageReceived follows IUnknown and 31 methods in
// the v1 ABI. edge exposes the event arguments but keeps the handler private.
type viewEvents struct {
	combridge.IUnknownVtbl
	_                     [31]uintptr
	addWebMessageReceived edge.ComProc
}

type frameHandler interface {
	handleMessage(*edge.ICoreWebView2WebMessageReceivedEventArgs)
}

func init() {
	combridge.RegisterVTable[combridge.IUnknown, frameHandler](
		"{57213f19-00e6-49fa-8e07-898ea01ecbd2}",
		func(this uintptr, _ *edge.ICoreWebView2, args *edge.ICoreWebView2WebMessageReceivedEventArgs) uintptr {
			combridge.Resolve[frameHandler](this).handleMessage(args)
			return 0
		})
}

func (d *desktop) listen() error {
	cb := combridge.New[frameHandler](d)
	defer cb.Close()
	methods := *(**viewEvents)(unsafe.Pointer(d.view))
	var token int64
	hr, _, _ := methods.addWebMessageReceived.Call(uintptr(unsafe.Pointer(d.view)), cb.Ref(), uintptr(unsafe.Pointer(&token)))
	if int32(hr) < 0 {
		return windows.Errno(hr)
	}
	return nil
}

// Commands are local to the embedded page. There is no additional HTTP
// endpoint and untrusted navigations cannot send window commands.
func (d *desktop) handleMessage(args *edge.ICoreWebView2WebMessageReceivedEventArgs) {
	source, err := args.GetSource()
	if err != nil || !strings.HasPrefix(source, d.url+"/") {
		return
	}
	command, err := args.TryGetWebMessageAsString()
	if err != nil {
		return
	}
	switch command {
	case "ready":
		d.sendState()
	case "close":
		win.PostMessage(d.hwnd, win.WM_CLOSE, 0, 0)
	case "minimize":
		win.PostMessage(d.hwnd, win.WM_SYSCOMMAND, win.SC_MINIMIZE, 0)
	case "maximize":
		action := uintptr(win.SC_MAXIMIZE)
		if win.IsZoomed(d.hwnd) {
			action = win.SC_RESTORE
		}
		win.PostMessage(d.hwnd, win.WM_SYSCOMMAND, action, 0)
	default:
		hit, ok := frameHits[command]
		if !ok || (hit != win.HTCAPTION && win.IsZoomed(d.hwnd)) {
			return
		}
		var p win.POINT
		if !win.GetCursorPos(&p) {
			return
		}
		win.ReleaseCapture()
		// Start the modal move/resize loop outside the WebView2 callback.
		pos := uintptr(uint16(p.X)) | uintptr(uint16(p.Y))<<16
		win.PostMessage(d.hwnd, win.WM_NCLBUTTONDOWN, hit, pos)
	}
}

var frameHits = map[string]uintptr{
	"move": win.HTCAPTION,
	"n":    win.HTTOP, "s": win.HTBOTTOM, "e": win.HTRIGHT, "w": win.HTLEFT,
	"nw": win.HTTOPLEFT, "ne": win.HTTOPRIGHT, "sw": win.HTBOTTOMLEFT, "se": win.HTBOTTOMRIGHT,
}

func (d *desktop) sendState() {
	if d.view == nil {
		return
	}
	state := "restored"
	if win.IsZoomed(d.hwnd) {
		state = "maximized"
	}
	if err := d.view.PostWebMessageAsString(state); err != nil {
		log.Print("Window state: ", err)
	}
}
