package store

import (
 "context"
 "database/sql"
 _ "embed"
 "errors"
 "fmt"
 "strings"

 _ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

func Open(path string) (*sql.DB, error) {
 db, err := sql.Open("sqlite", path)
 if err != nil { return nil, err }
 db.SetMaxOpenConns(1)
 db.SetMaxIdleConns(1)
 if err = initialize(db); err != nil {
  db.Close()
  return nil, err
 }
 return db, nil
}

func initialize(db *sql.DB) error {
 if _, err := db.Exec("PRAGMA foreign_keys=ON; PRAGMA busy_timeout=5000;"); err != nil { return err }
 tx, err := db.Begin()
 if err != nil { return err }
 defer tx.Rollback()
 var version int
 if err = tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil { return err }
 switch version {
 case 0:
  if _, err = tx.Exec(schema); err != nil { return err }
  fallthrough
 case 1:
  if _, err = tx.Exec(photosSchema); err != nil { return err }
 case 2:
 default:
  return fmt.Errorf("unsupported database version %d", version)
 }
 return tx.Commit()
}

var ErrInvalidBatch = errors.New("expected nonblank names and an optional count for one item")

// BatchAdd accepts an exact count only for one nonblank name. Never infer
// counts for an entire pasted list from a single input field.
func BatchAdd(ctx context.Context, db *sql.DB, location int64, names []string, quantity *int64, photo *Photo) (int, error) {
 mode := "presence"
 if quantity != nil {
  if *quantity < 1 || *quantity > maxQuantity { return 0,ErrInvalidBatch }
  mode = "exact"
 }
 tx, err := db.BeginTx(ctx,nil)
 if err != nil { return 0,err }
 defer tx.Rollback()
 var count int
 for _, name := range names {
  name = strings.TrimSpace(name)
  if name == "" { continue }
  if count > 0 && (quantity != nil || photo != nil) { return 0,ErrInvalidBatch }
  result, err := tx.ExecContext(ctx,"INSERT INTO items(name) VALUES(?)",name)
  if err != nil { return 0,err }
  id, err := result.LastInsertId()
  if err != nil { return 0,err }
  if _,err = tx.ExecContext(ctx,"INSERT INTO stock(item_id,location_id,mode,quantity) VALUES(?,?,?,?)",id,location,mode,quantity); err != nil { return 0,err }
  if photo != nil {
   if _,err = insertPhoto(ctx,tx,id,photo); err != nil { return 0,err }
  }
  count++
 }
 if count == 0 { return 0,ErrInvalidBatch }
 if err = tx.Commit(); err != nil { return 0,err }
 return count,nil
}
