package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/lxn/win"
	"golang.org/x/sys/windows"
)

// Opt in on a Windows desktop with WebView2. Exercise a real navigation,
// a refresh and the same close message as the title bar button.
func TestNativeWindow(t *testing.T) {
	if os.Getenv("EMBEDSTOCK_WINDOW_TEST") != "1" {
		t.Skip("requires a Windows desktop")
	}
	t.Setenv("LOCALAPPDATA", t.TempDir())
	ready := make(chan string, 1)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<script>
				if (!sessionStorage.seen) { sessionStorage.seen=1; location.reload() }
				else {
					let maximized=false
					chrome.webview.addEventListener('message',({data})=>{
						if(data==='maximized' && !maximized) {
							maximized=true
							chrome.webview.postMessage('maximize')
						} else if (data==='restored' && maximized) {
							fetch('/ready?scale='+devicePixelRatio)
						}
					})
					chrome.webview.postMessage('maximize')
				}
			</script>`))
		case "/ready":
			select {
			case ready <- r.URL.Query().Get("scale"):
			default:
			}
		}
	}))
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- runWindow(ctx, s.URL) }()
	var scale string
	select {
	case scale = <-ready:
	case err := <-done:
		t.Fatalf("window exited before reload: %v", err)
	case <-ctx.Done():
		t.Fatal("window did not load")
	}
	name, _ := windows.UTF16PtrFromString("EmbedStock")
	hwnd := win.FindWindow(name, name)
	var pid uint32
	win.GetWindowThreadProcessId(hwnd, &pid)
	if int(pid) != os.Getpid() || !win.IsWindowVisible(hwnd) {
		t.Fatal("expected our visible window")
	}
	if win.GetWindowLong(hwnd, win.GWL_STYLE)&win.WS_CAPTION != 0 || win.IsZoomed(hwnd) {
		t.Error("expected a restored window without native caption")
	}
	dpi := win.GetDpiForWindow(hwnd)
	ratio, err := strconv.ParseFloat(scale, 64)
	t.Logf("window DPI %d, WebView2 pixel ratio %s", dpi, scale)
	if err != nil || int(ratio*96+0.5) != int(dpi) {
		t.Errorf("window and WebView2 scales differ")
	}
	if win.PostMessage(hwnd, win.WM_CLOSE, 0, 0) == 0 {
		t.Fatal("cannot post WM_CLOSE")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("window did not exit")
	}
}
