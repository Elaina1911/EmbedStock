package store

import (
 "context"
 "path/filepath"
 "testing"
)

func TestMove(t *testing.T) {
 db,err:=Open(filepath.Join(t.TempDir(),"stock.db"))
 if err!=nil { t.Fatal(err) }
 defer db.Close()
 _,err=db.Exec("INSERT INTO locations(id,code) VALUES(1,'A'),(2,'B'),(3,'C'); INSERT INTO items(id,name) VALUES(1,'MCU'); INSERT INTO stock(item_id,location_id,quantity,mode) VALUES(1,1,10,'exact'),(1,2,2,'exact'),(1,3,NULL,'presence')")
 if err!=nil { t.Fatal(err) }
 ctx:=context.Background()
 n:=int64(3)
 qty:=int64(10)
 previous:=StockState{Mode:"exact",Quantity:&qty}
 if err=Move(ctx,db,1,1,2,&n,previous);err!=nil {t.Fatal(err)}
 qty=7
 if err=Move(ctx,db,1,1,3,nil,previous);err==nil {t.Fatal("expected incompatible modes")}
 if err=Move(ctx,db,1,1,999,nil,previous);err==nil {t.Fatal("expected missing destination")}
 for loc,want:=range map[int]int{1:7,2:5} {
  var got int
  if err=db.QueryRow("SELECT quantity FROM stock WHERE item_id=1 AND location_id=?",loc).Scan(&got);err!=nil||got!=want {t.Fatalf("location %d: got %d want %d err %v",loc,got,want,err)}
 }
 if err=Move(ctx,db,1,1,2,nil,previous);err!=nil {t.Fatal(err)}
 var got int
 if err=db.QueryRow("SELECT quantity FROM stock WHERE item_id=1 AND location_id=2").Scan(&got);err!=nil||got!=12 {t.Fatalf("merged: %d %v",got,err)}
 if err=db.QueryRow("SELECT count(*) FROM stock WHERE location_id=1").Scan(&got);err!=nil||got!=0 {t.Fatalf("source: %d %v",got,err)}
}
