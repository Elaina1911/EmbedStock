package httpapi

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/Elaina1911/EmbedStock/internal/store"
)

func TestItemPhotos(t *testing.T) {
	dir := t.TempDir()
	db, err := store.Open(filepath.Join(dir, "inventory.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	h := New(db)
	call := func(method, path string, body any, status int) []byte {
		t.Helper()
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		r := httptest.NewRequest(method, path, bytes.NewReader(data))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != status {
			t.Fatalf("%s %s: %d %s", method, path, w.Code, w.Body.String())
		}
		return w.Body.Bytes()
	}
	makeJPEG := func(width int) []byte {
		var b bytes.Buffer
		if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, width, 240)), nil); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	data := makeJPEG(320)
	call("POST", "/api/locations", map[string]string{"code": "A"}, 200)
	call("POST", "/api/locations", map[string]string{"code": "B"}, 200)
	batch := map[string]any{"location_id": 1, "names": []string{"板子"}}
	for _, bad := range [][]byte{[]byte("invalid"), data[:len(data)/2], makeJPEG(1601), make([]byte, 700*1024+1)} {
		batch["photo"] = bad
		call("POST", "/api/batch", batch, 400)
	}
	batch["photo"] = data
	batch["names"] = []string{"A", "B"}
	call("POST", "/api/batch", batch, 400)
	batch["names"] = []string{"板子"}
	call("POST", "/api/batch", batch, 200)
	previous := map[string]string{"mode": "presence"}
	call("POST", "/api/move", map[string]any{"item_id": 1, "from": 1, "to": 2, "previous": previous}, 200)
	if !bytes.Contains(call("GET", "/api/search?location=2", nil, 200), []byte(`"photo_id":1`)) {
		t.Fatal("missing cover after move")
	}
	if !bytes.Equal(call("GET", "/api/photos/1", nil, 200), data) {
		t.Fatal("JPEG changed")
	}
	thumb := call("GET", "/api/photos/1?thumb=1", nil, 200)
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(thumb))
	if err != nil || cfg.Width != 120 || cfg.Height != 120 {
		t.Fatalf("thumbnail %v %v", cfg, err)
	}
	path := filepath.Join(dir, "backup.db")
	if err := os.WriteFile(path, call("GET", "/api/backup", nil, 200), 0600); err != nil {
		t.Fatal(err)
	}
	snapshot, err := store.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer snapshot.Close()
	var restored []byte
	if err := snapshot.QueryRow("SELECT jpeg FROM item_photos WHERE item_id=1").Scan(&restored); err != nil || !bytes.Equal(restored, data) {
		t.Fatal("missing photo in snapshot", err)
	}
	route := "/api/items/1/photo"
	call("PUT", route, map[string]any{"previous": 0, "photo": data}, 409)
	call("PUT", route, map[string]any{"previous": 1, "photo": makeJPEG(160)}, 200)
	call("GET", "/api/photos/1", nil, 404)
	call("DELETE", route, map[string]int{"previous": 1}, 409)
	call("GET", "/api/photos/2", nil, 200)
	call("DELETE", route, map[string]int{"previous": 2}, 200)
	call("GET", "/api/photos/2", nil, 404)
	call("PUT", route, map[string]any{"previous": 0, "photo": data}, 200)
	call("DELETE", "/api/stock/1/2", map[string]any{"previous": previous}, 200)
	call("GET", "/api/photos/3", nil, 200)
	call("POST", "/api/stock/adjust", map[string]any{"item_id": 1, "location_id": 1, "action": "restock", "previous": map[string]string{"mode": "empty"}}, 200)
	call("GET", "/api/photos/3", nil, 200)
	call("DELETE", "/api/stock/1/1", map[string]any{"previous": previous}, 200)
	call("DELETE", "/api/items/1", nil, 200)
	call("GET", "/api/photos/3", nil, 404)
}
