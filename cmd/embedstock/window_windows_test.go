package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	cache := t.TempDir()
	t.Setenv("LOCALAPPDATA", cache)
	ready := make(chan string, 1)
	local := http.NewServeMux()
	local.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			w.Header().Set("Content-Type", "text/html")
			w.Write([]byte(`<script>
				if (!sessionStorage.seen) { sessionStorage.seen=1; location.reload() }
				else {
					let maximized=false
					const toggle=()=>fetch('/api/window/maximize',{method:'POST',headers:{
						'X-EmbedStock-Window':new URLSearchParams(location.hash.slice(1)).get('window')
					}})
					chrome.webview.addEventListener('message',({data})=>{
						if(data==='maximized' && !maximized) {
							maximized=true
							toggle()
						} else if (data==='restored' && maximized) {
							fetch('/ready?scale='+devicePixelRatio)
						}
					})
					toggle()
				}
			</script>`))
		case "/ready":
			select {
			case ready <- r.URL.Query().Get("scale"):
			default:
			}
		}
	})
	s := httptest.NewServer(localOnly(local))
	defer s.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- launchPortable(func(window desktopWindow) error { return window(ctx, s.URL, local) })
	}()
	var scale string
	select {
	case scale = <-ready:
	case err := <-done:
		t.Fatalf("window exited before reload: %v", err)
	case <-ctx.Done():
		t.Fatal("window did not load")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	name, _ := windows.UTF16PtrFromString(instanceClass(exe))
	hwnd := win.FindWindow(name, nil)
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
	waitState := func(matches func() bool) {
		t.Helper()
		deadline := time.Now().Add(3 * time.Second)
		for !matches() {
			if time.Now().After(deadline) {
				select {
				case err := <-done:
					t.Fatalf("window exited early: %v", err)
				default:
					t.Fatalf("window state mismatch: minimized=%t maximized=%t", win.IsIconic(hwnd), win.IsZoomed(hwnd))
				}
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	for _, maximized := range []bool{false, true} {
		t.Logf("testing minimize and relaunch, maximized=%v", maximized)
		if maximized {
			win.SendMessage(hwnd, win.WM_SYSCOMMAND, win.SC_MAXIMIZE, 0)
			waitState(func() bool { return win.IsZoomed(hwnd) })
		}
		win.SendMessage(hwnd, win.WM_SYSCOMMAND, win.SC_MINIMIZE, 0)
		waitState(func() bool { return win.IsIconic(hwnd) })
		if err := launchPortable(func(desktopWindow) error {
			t.Error("second launch started a server")
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		waitState(func() bool { return !win.IsIconic(hwnd) && win.IsZoomed(hwnd) == maximized })
		if win.FindWindow(name, nil) != hwnd {
			t.Fatal("window was replaced")
		}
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
	// The WebView2 browser is a separate process. Its profile is held
	// exclusively until it finishes exiting, even after WM_CLOSE returns.
	lock := filepath.Join(cache, "EmbedStock", "WebView2", "EBWebView", "lockfile")
	waitState(func() bool {
		_, err := os.Stat(lock)
		return os.IsNotExist(err)
	})
}
