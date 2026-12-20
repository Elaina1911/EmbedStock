package store

import (
	"database/sql"
	"path/filepath"
	"testing"
)

func TestPhotoMigration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "old.db")
	old, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = old.Exec(schema + `
 PRAGMA user_version=1;
 INSERT INTO items(id,name) VALUES(41,'旧器件');
 INSERT INTO locations(id,code) VALUES(7,'A01');
 INSERT INTO stock(item_id,location_id,mode,quantity) VALUES(41,7,'estimated',8);`); err != nil {
		t.Fatal(err)
	}
	if err = old.Close(); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		db, err := Open(path)
		if err != nil {
			t.Fatal(err)
		}
		var version, remaining int
		if err = db.QueryRow("PRAGMA user_version").Scan(&version); err != nil || version != 2 {
			t.Fatal(version, err)
		}
		if err = db.QueryRow(`SELECT quantity FROM stock s JOIN items i ON s.item_id=i.id LEFT JOIN item_photos p ON i.id=p.item_id
    WHERE i.name='旧器件' AND i.id=41 AND location_id=7 AND mode='estimated' AND p.id IS NULL`).Scan(&remaining); err != nil || remaining != 8 {
			t.Fatal(remaining, err)
		}
		if err = db.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
