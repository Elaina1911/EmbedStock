package store

import (
	"context"
	"database/sql"
	"errors"
)

// Keep the cover and its small list preview in the same SQLite snapshot as
// the item. A fresh ID on replace also identifies stale edits across devices.
const photosSchema = `
CREATE TABLE item_photos (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 item_id INTEGER NOT NULL UNIQUE REFERENCES items(id) ON DELETE CASCADE,
 jpeg BLOB NOT NULL CHECK(length(jpeg) BETWEEN 1 AND 716800),
 thumbnail BLOB NOT NULL CHECK(length(thumbnail) BETWEEN 1 AND 65536)
);
PRAGMA user_version=2;`

type Photo struct {
	JPEG, Thumbnail []byte
}

func insertPhoto(ctx context.Context, tx *sql.Tx, item int64, photo *Photo) (int64, error) {
	result, err := tx.ExecContext(ctx, "INSERT INTO item_photos(item_id,jpeg,thumbnail) VALUES(?,?,?)", item, photo.JPEG, photo.Thumbnail)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// ReplacePhoto requires the photo ID the caller saw. Zero means no cover.
func ReplacePhoto(ctx context.Context, db *sql.DB, item, previous int64, photo *Photo) (int64, error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	if previous != 0 {
		result, err := tx.ExecContext(ctx, "DELETE FROM item_photos WHERE item_id=? AND id=?", item, previous)
		if err != nil {
			return 0, err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return 0, err
		}
		if n != 1 {
			return 0, errors.New("photo changed")
		}
	}
	var id int64
	if photo != nil {
		id, err = insertPhoto(ctx, tx, item, photo)
		if err != nil {
			return 0, err
		}
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return id, nil
}
