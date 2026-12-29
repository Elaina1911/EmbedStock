package httpapi

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Elaina1911/EmbedStock/internal/store"
)

func TestStockLifecycle(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "stock.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := New(db)
	call := func(method, path, body string, status int) string {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != status {
			t.Fatalf("%s %s %s: got %d want %d %s", method, path, body, w.Code, status, w.Body.String())
		}
		return w.Body.String()
	}
	search := func(query string, count int) {
		t.Helper()
		var rows []struct {
			ID   int
			Mode string
		}
		data := call("GET", "/api/search?"+query, "", 200)
		if json.Unmarshal([]byte(data), &rows) != nil || len(rows) != count {
			t.Fatalf("%s: %s", query, data)
		}
	}
	call("POST", "/api/locations", `{"code":"A01"}`, 200)
	call("POST", "/api/locations", `{"code":"B02"}`, 200)
	call("POST", "/api/batch", `{"names":["CH340C"],"location_id":1,"quantity":10}`, 200)
	// Simulate another device moving the whole row before an old editor saves.
	call("POST", "/api/move", `{"item_id":1,"from":1,"to":2,"previous":{"mode":"exact","quantity":10}}`, 200)
	call("PUT", "/api/stock", `{"item_id":1,"location_id":1,"mode":"exact","quantity":9,"previous":{"mode":"exact","quantity":10}}`, 409)
	search("location=1", 0)
	call("PUT", "/api/stock", `{"item_id":1,"location_id":2,"mode":"exact","quantity":8}`, 400)
	call("POST", "/api/stock/adjust", `{"item_id":1,"location_id":2,"action":"use","amount":11,"previous":{"mode":"exact","quantity":10}}`, 400)
	take := `{"item_id":1,"location_id":2,"action":"use","amount":3,"previous":{"mode":"exact","quantity":10}}`
	call("POST", "/api/stock/adjust", take, 200)
	call("POST", "/api/stock/adjust", take, 409)
	call("DELETE", "/api/stock/1/2", `{"previous":{"mode":"exact","quantity":10}}`, 409)
	call("POST", "/api/move", `{"item_id":1,"from":2,"to":1,"previous":{"mode":"exact","quantity":10}}`, 409)
	call("POST", "/api/stock/adjust", `{"item_id":1,"location_id":2,"action":"use","amount":7,"previous":{"mode":"exact","quantity":7}}`, 200)
	search("", 0)
	search("scope=empty&q=ch340", 1)
	search("scope=all&location=1", 0)
	search("scope=all", 1)
	// A backup made while the bin is empty must keep the recoverable item.
	path := filepath.Join(t.TempDir(), "snapshot.db")
	if err := os.WriteFile(path, []byte(call("GET", "/api/backup", "", 200)), 0600); err != nil {
		t.Fatal(err)
	}
	restored, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer restored.Close()
	h = New(restored)
	search("scope=empty&q=CH340C", 1)
	call("GET", "/api/search?scope=oops", "", 400)
	add := `{"item_id":1,"location_id":1,"action":"restock","amount":20,"previous":{"mode":"empty"}}`
	call("POST", "/api/stock/adjust", add, 200)
	call("POST", "/api/stock/adjust", add, 409)
	call("POST", "/api/stock/adjust", `{"item_id":1,"location_id":2,"action":"restock","previous":{"mode":"empty"}}`, 200)
	call("POST", "/api/stock/adjust", `{"item_id":1,"location_id":2,"action":"restock","amount":2,"previous":{"mode":"presence"}}`, 400)
	search("scope=empty", 0)
	search("item_id=1", 2)
	search("scope=all&suggest=ch340", 2)
	call("DELETE", "/api/items/1", "", 409)
	call("PUT", "/api/stock", `{"item_id":1,"location_id":1,"mode":"estimated","quantity":20,"previous":{"mode":"exact","quantity":20}}`, 200)
	call("POST", "/api/stock/adjust", `{"item_id":1,"location_id":1,"action":"restock","amount":2,"previous":{"mode":"estimated","quantity":20}}`, 200)
	call("POST", "/api/stock/adjust", `{"item_id":1,"location_id":1,"action":"restock","amount":9007199254740991,"previous":{"mode":"estimated","quantity":22}}`, 400)
	call("DELETE", "/api/stock/1/1", `{"previous":{"mode":"estimated","quantity":22}}`, 200)
	call("DELETE", "/api/stock/1/2", `{"previous":{"mode":"presence"}}`, 200)
	call("POST", "/api/batch", `{"names":["CH340C"],"location_id":1}`, 200)
	search("scope=all", 2)
	search("scope=all&suggest=CH340C", 2)
	call("POST", "/api/batch", `{"names":["CH3401","CH3402","CH3403","CH3404","CH3405","CH3406","CH3407","CH3408"],"location_id":1}`, 200)
	search("scope=all&suggest=CH340", 8)
	search("scope=all&item_id=1", 1)
	call("DELETE", "/api/items/1", "", 200)
	search("scope=all&q=CH340C", 1)
}

func TestLegacySaveAfterRemoval(t *testing.T) {
	db, err := store.Open(filepath.Join(t.TempDir(), "stock.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("INSERT INTO locations(code) VALUES('A'); INSERT INTO items(name) VALUES('CH340C')"); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("PUT", "/api/stock", strings.NewReader(`{"item_id":1,"location_id":1,"mode":"exact","quantity":9}`))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	New(db).ServeHTTP(w, req)
	var n int
	if err = db.QueryRow("SELECT count(*) FROM stock").Scan(&n); err != nil || n != 0 || w.Code != 400 {
		t.Fatalf("old save after removal: HTTP %d, stock rows %d, %v", w.Code, n, err)
	}
}
