package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lxn/win"
)

func TestFrameBoundToDesktop(t *testing.T) {
	const origin = "http://127.0.0.1:8080"
	mux := http.NewServeMux()
	var sent []uintptr
	key, detach, err := bindFrame(mux, origin, func(action uintptr) bool {
		sent = append(sent, action)
		return true
	})
	if err != nil {
		t.Fatal(err)
	}
	check := func(method, command, from, token string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, origin+"/api/window/"+command, nil)
		req.Header.Set("Origin", from)
		req.Header.Set("X-EmbedStock-Window", token)
		rec := httptest.NewRecorder()
		localOnly(mux).ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s %s got %d, want %d", method, command, rec.Code, want)
		}
	}
	check("GET", "close", origin, key, 405)
	check("POST", "close", origin, "", 403)
	check("POST", "close", origin, "another-launch", 403)
	check("POST", "close", "", key, 403)
	check("POST", "close", "http://127.0.0.1:1234", key, 403)
	check("POST", "unknown", origin, key, 400)
	check("POST", "maximize", origin, key, 204)
	detach()
	check("POST", "close", origin, key, 503)
	if len(sent) != 1 || sent[0] != win.HTMAXBUTTON {
		t.Fatalf("unexpected window actions: %v", sent)
	}
}
