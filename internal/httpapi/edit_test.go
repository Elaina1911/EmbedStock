package httpapi

import (
 "net/http/httptest"
 "strings"
 "testing"
 "path/filepath"
 "github.com/Elaina1911/EmbedStock/internal/store"
)

func TestEdit(t *testing.T){
 db,e:=store.Open(filepath.Join(t.TempDir(),"test.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 _,e=db.Exec("INSERT INTO locations(id,code) VALUES(1,'A'); INSERT INTO items(id,name) VALUES(1,'MCU'); INSERT INTO stock(item_id,location_id,mode) VALUES(1,1,'presence')")
 if e!=nil{t.Fatal(e)}
 h:=New(db)
 call:=func(method,path,body string,status int){
  t.Helper()
  r:=httptest.NewRequest(method,path,strings.NewReader(body));r.Header.Set("Content-Type","application/json")
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=status{t.Fatalf("%s %s: %d %s",method,path,w.Code,w.Body.String())}
 }
 call("PUT","/api/items/1",`{"name":"HPM5361","unit":"片"}`,200)
 call("PUT","/api/stock",`{"item_id":1,"location_id":1,"mode":"exact","quantity":12,"previous":{"mode":"presence"}}`,200)
 call("PUT","/api/stock",`{"item_id":1,"location_id":1,"mode":"presence","quantity":12,"previous":{"mode":"exact","quantity":12}}`,400)
 call("DELETE","/api/items/1","",409)
 call("DELETE","/api/locations/1","",409)
 var n int
 if e=db.QueryRow("SELECT quantity FROM stock WHERE item_id=1").Scan(&n);e!=nil||n!=12{t.Fatalf("quantity %d %v",n,e)}
 call("DELETE","/api/stock/1/1",`{"previous":{"mode":"exact","quantity":12}}`,200)
 call("DELETE","/api/items/1","",200)
 call("DELETE","/api/locations/1","",200)
}
