package main

import (
	"crypto/rand"
	"encoding/hex"
	"log"
	"net/http"
	"sync"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

// Only the native launch receives this capability, in the URL fragment so
// navigation, referrers and access logs never include it. The phone mux and
// headless service never install this handler.
func bindFrame(local *http.ServeMux, origin string, post func(uintptr) bool) (string, func(), error) {
	var secret [16]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return "", nil, err
	}
	key := hex.EncodeToString(secret[:])
	var mu sync.Mutex
	local.HandleFunc("POST /api/window/{command}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != origin || r.Header.Get("X-EmbedStock-Window") != key {
			w.WriteHeader(http.StatusForbidden)
			return
		}
		action, ok := frameActions[r.PathValue("command")]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		mu.Lock()
		sent := post != nil && post(action)
		mu.Unlock()
		if !sent {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
	// Stop pending requests from posting to a destroyed or reused HWND.
	return key, func() {
		mu.Lock()
		post = nil
		mu.Unlock()
	}, nil
}

const frameMessage = win.WM_APP + 1

var getAsyncKeyState = windows.NewLazySystemDLL("user32.dll").NewProc("GetAsyncKeyState")

var frameActions = map[string]uintptr{
	"ready": win.HTCLIENT, "close": win.HTCLOSE,
	"minimize": win.HTMINBUTTON, "maximize": win.HTMAXBUTTON,
	"move": win.HTCAPTION,
	"n":    win.HTTOP, "s": win.HTBOTTOM, "e": win.HTRIGHT, "w": win.HTLEFT,
	"nw": win.HTTOPLEFT, "ne": win.HTTOPRIGHT, "sw": win.HTBOTTOMLEFT, "se": win.HTBOTTOMRIGHT,
}

// Only the window thread may touch the WebView or initiate a drag.
func (d *desktop) frameCommand(hit uintptr) {
	switch hit {
	case win.HTCLIENT:
		d.sendState()
	case win.HTCLOSE:
		win.PostMessage(d.hwnd, win.WM_CLOSE, 0, 0)
	case win.HTMINBUTTON:
		win.PostMessage(d.hwnd, win.WM_SYSCOMMAND, win.SC_MINIMIZE, 0)
	case win.HTMAXBUTTON:
		action := uintptr(win.SC_MAXIMIZE)
		if win.IsZoomed(d.hwnd) {
			action = win.SC_RESTORE
		}
		win.PostMessage(d.hwnd, win.WM_SYSCOMMAND, action, 0)
	default:
		down, _, _ := getAsyncKeyState.Call(win.VK_LBUTTON)
		if (hit != win.HTCAPTION && win.IsZoomed(d.hwnd)) || int16(down) >= 0 {
			return
		}
		var p win.POINT
		if !win.GetCursorPos(&p) {
			return
		}
		win.ReleaseCapture()
		pos := uintptr(uint16(p.X)) | uintptr(uint16(p.Y))<<16
		win.PostMessage(d.hwnd, win.WM_NCLBUTTONDOWN, hit, pos)
	}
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
