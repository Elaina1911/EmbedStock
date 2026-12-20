package store

import (
 "context"
 "path/filepath"
 "testing"
)

func TestBatchAdd(t *testing.T) {
 path := filepath.Join(t.TempDir(),"stock.db")
 db,err := Open(path)
 if err != nil { t.Fatal(err) }
 if _,err = db.Exec("INSERT INTO locations(id,code) VALUES(1,'B01')"); err != nil { t.Fatal(err) }
 n,err := BatchAdd(context.Background(),db,1,[]string{" HPM5361 ","","六轴 IMU"},nil,nil)
 if err != nil || n != 2 { t.Fatalf("batch: %d %v",n,err) }
 if _,err = BatchAdd(context.Background(),db,999,[]string{"invalid"},nil,nil); err == nil { t.Fatal("expected foreign key failure") }
 quantity:=int64(3)
 if _,err = BatchAdd(context.Background(),db,1,[]string{"one","two"},&quantity,nil); err != ErrInvalidBatch { t.Fatalf("expected rollback, got %v",err) }
 if err = db.Close(); err != nil { t.Fatal(err) }
 db,err = Open(path)
 if err != nil { t.Fatal(err) }
 defer db.Close()
 var count int
 if err = db.QueryRow("SELECT count(*) FROM items").Scan(&count); err != nil || count != 2 { t.Fatalf("items: %d %v",count,err) }
 if err = db.QueryRow("SELECT count(*) FROM stock WHERE location_id=1 AND quantity IS NULL").Scan(&count); err != nil || count != 2 { t.Fatalf("stock: %d %v",count,err) }
}
