package httpapi

import (
	"bytes"
	"database/sql"
	"errors"
	"image"
	"image/jpeg"
	"net/http"
	"strconv"

	"github.com/Elaina1911/EmbedStock/internal/store"
)

// Check dimensions before decoding. The base64 JPEG plus JSON must fit the
// existing 1 MiB request cap. Generate the preview outside the write lock.
func parsePhoto(data []byte) (*store.Photo, error) {
	invalid := errors.New("invalid photo")
	if len(data) == 0 || len(data) > 700<<10 {
		return nil, invalid
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 1600 || cfg.Height > 1600 {
		return nil, invalid
	}
	r := bytes.NewReader(data)
	src, err := jpeg.Decode(r)
	if err != nil || r.Len() != 0 {
		return nil, invalid
	}
	size := min(120, cfg.Width, cfg.Height)
	thumb := image.NewRGBA(image.Rect(0, 0, size, size))
	side := min(cfg.Width, cfg.Height)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			thumb.Set(x, y, src.At((cfg.Width-side)/2+x*side/size, (cfg.Height-side)/2+y*side/size))
		}
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, thumb, &jpeg.Options{Quality: 85}); err != nil {
		return nil, err
	}
	return &store.Photo{JPEG: data, Thumbnail: buf.Bytes()}, nil
}

func photoRoutes(m *http.ServeMux, db *sql.DB) {
	m.HandleFunc("GET /api/photos/{id}", func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			fail(w, 400, "invalid id")
			return
		}
		query := "SELECT jpeg FROM item_photos WHERE id=?"
		if r.URL.Query().Get("thumb") == "1" {
			query = "SELECT thumbnail FROM item_photos WHERE id=?"
		}
		var data []byte
		err = db.QueryRowContext(r.Context(), query, id).Scan(&data)
		if errors.Is(err, sql.ErrNoRows) {
			fail(w, 404, "not found")
			return
		}
		if err != nil {
			fail(w, 500, "query failed")
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, no-store")
		w.Write(data)
	})
	change := func(w http.ResponseWriter, r *http.Request) {
		item, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
		if err != nil || item <= 0 {
			fail(w, 400, "invalid id")
			return
		}
		var p struct {
			Previous *int64
			Photo    []byte
		}
		if !decode(w, r, &p) {
			return
		}
		if p.Previous == nil || *p.Previous < 0 {
			fail(w, 400, "invalid id")
			return
		}
		var photo *store.Photo
		if r.Method == http.MethodPut {
			photo, err = parsePhoto(p.Photo)
			if err != nil {
				fail(w, 400, "invalid photo")
				return
			}
		} else if *p.Previous == 0 || p.Photo != nil {
			fail(w, 400, "invalid id")
			return
		}
		id, err := store.ReplacePhoto(r.Context(), db, item, *p.Previous, photo)
		if err != nil {
			fail(w, 409, "photo conflict")
			return
		}
		reply(w, map[string]int64{"photo_id": id})
	}
	m.HandleFunc("PUT /api/items/{id}/photo", change)
	m.HandleFunc("DELETE /api/items/{id}/photo", change)
}
