package main

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDesktopLifetime(t *testing.T) {
	failed := errors.New("window could not initialize")
	for _, action := range []string{"close", "quit", "startup error"} {
		t.Run(action, func(t *testing.T) {
			port := freePort(t)
			dir := t.TempDir()
			var want error
			if action == "startup error" {
				want = failed
			}
			window := func(ctx context.Context, url string, _ *http.ServeMux) error {
				if want != nil {
					return want
				}
				client := http.Client{Timeout: 2 * time.Second}
				// Ordinary navigation must not shut down the window host.
				for _, path := range []string{"/", "/api/locations", "/"} {
					resp, err := client.Get(url + path)
					if err != nil {
						return err
					}
					resp.Body.Close()
					if resp.StatusCode != 200 {
						return errors.New(resp.Status)
					}
				}
				if action == "close" {
					return nil
				}
				resp, err := client.Post(url+"/api/quit", "", nil)
				if err != nil {
					return err
				}
				resp.Body.Close()
				if resp.StatusCode != 200 {
					return errors.New(resp.Status)
				}
				select {
				case <-ctx.Done():
					return nil
				case <-time.After(2 * time.Second):
					return errors.New("quit did not stop window")
				}
			}
			if err := serve(dir, port, "", false, nil, window); !errors.Is(err, want) {
				t.Fatalf("got %v, want %v", err, want)
			}
			l, err := net.Listen("tcp4", "127.0.0.1:"+port)
			if err != nil {
				t.Fatalf("port still in use: %v", err)
			}
			l.Close()
		})
	}
}

func TestOccupiedPortDoesNotOpenWindowOrCreateDatabase(t *testing.T) {
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	_, port, _ := net.SplitHostPort(l.Addr().String())
	dir := t.TempDir()
	err = serve(dir, port, "", false, nil, func(context.Context, string, *http.ServeMux) error {
		t.Error("opened window on another process's port")
		return nil
	})
	if err == nil {
		t.Fatal("expected a bind failure")
	}
	if _, err = os.Stat(filepath.Join(dir, "inventory.db")); !os.IsNotExist(err) {
		t.Fatal("unexpected database", err)
	}
}

func TestDesktopShutdownKeepsPairingButReleasesPhonePort(t *testing.T) {
	dir := t.TempDir()
	addresses := []string{"127.0.0.2"}
	a := testAccess(t, dir, &addresses)
	if err := a.set(true); err != nil {
		t.Fatal(err)
	}
	token := a.token
	if len(a.status().Links) != 1 {
		t.Fatal("no test listener")
	}
	a.close()
	l, err := net.Listen("tcp4", addresses[0]+":"+a.port)
	if err != nil {
		t.Fatal(err)
	}
	l.Close()
	if next := testAccess(t, dir, &addresses); next.token != token || len(next.status().Links) != 1 {
		t.Fatal("phone access was not restored")
	}
}
