package store

import (
 "context"
 "database/sql"
 _ "embed"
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
  if _, err = tx.Exec("PRAGMA user_version=1"); err != nil { return err }
 case 1:
 default:
  return fmt.Errorf("unsupported database version %d", version)
 }
 return tx.Commit()
}

func BatchAdd(ctx context.Context, db *sql.DB, location int64, names []string) (int, error) {
 tx, err := db.BeginTx(ctx,nil)
 if err != nil { return 0,err }
 defer tx.Rollback()
 var count int
 for _, name := range names {
  name = strings.TrimSpace(name)
  if name == "" { continue }
  result, err := tx.ExecContext(ctx,"INSERT INTO items(name) VALUES(?)",name)
  if err != nil { return 0,err }
  id, err := result.LastInsertId()
  if err != nil { return 0,err }
  if _,err = tx.ExecContext(ctx,"INSERT INTO stock(item_id,location_id,mode) VALUES(?,?,'presence')",id,location); err != nil { return 0,err }
  count++
 }
 if err = tx.Commit(); err != nil { return 0,err }
 return count,nil
}
