package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/Elaina1911/EmbedStock/internal/store"
)

func TestLegacyStartup(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, "旧库存.db")
	portable := filepath.Join(root, "便携 程序", "data")
	dest := filepath.Join(portable, "inventory.db")
	db, err := store.Open(legacy)
	if err != nil {
		t.Fatal(err)
	}
	// Recreate the previous release, before cover photos.
	if _, err = db.Exec("DROP TABLE item_photos; PRAGMA user_version=1; INSERT INTO items(name) VALUES('旧库存')"); err != nil {
		t.Fatal(err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	original := read(legacy)
	if err = prepareData(portable, "", legacy, nil); err == nil {
		t.Fatal("unattended migration")
	}
	decline := func(src, dst string) (bool, error) { return false, nil }
	if err = prepareData(portable, "", legacy, decline); !errors.Is(err, errCancelled) {
		t.Fatal(err)
	}
	if _, err = os.Stat(dest); !os.IsNotExist(err) {
		t.Fatal("cancelled migration created a database")
	}
	called := 0
	approve := func(src, dst string) (bool, error) {
		called++
		if src != legacy || dst != dest {
			t.Fatal(src, dst)
		}
		return true, nil
	}
	if err = prepareData(portable, "", legacy, approve); err != nil {
		t.Fatal(err)
	}
	copyDB, err := store.Open(dest)
	if err != nil {
		t.Fatal(err)
	}
	var name string
	if err = copyDB.QueryRow("SELECT name FROM items").Scan(&name); err != nil || name != "旧库存" {
		t.Fatal(name, err)
	}
	if _, err = copyDB.Exec("UPDATE items SET name='已更新'"); err != nil {
		t.Fatal(err)
	}
	if err = copyDB.Close(); err != nil {
		t.Fatal(err)
	}
	updated := read(dest)
	if err = prepareData(portable, "", legacy, approve); err != nil {
		t.Fatal(err)
	}
	if called != 1 || !bytes.Equal(updated, read(dest)) || !bytes.Equal(original, read(legacy)) {
		t.Fatal("unexpected second migration or file changes")
	}
}

func TestFreshStartupAndInvalidLegacy(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, "old.db")
	dir := filepath.Join(root, "data")
	if err := prepareData(dir, "", legacy, nil); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	approve := func(string, string) (bool, error) { return true, nil }
	if err := prepareData(dir, "", legacy, approve); err == nil {
		t.Fatal("accepted invalid database")
	}
	if _, err := os.Stat(filepath.Join(dir, "inventory.db")); !os.IsNotExist(err) {
		t.Fatal("invalid database installed")
	}
}
