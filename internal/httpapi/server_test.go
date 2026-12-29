package httpapi

import (
 "net/http/httptest"
 "strings"
 "testing"
 "path/filepath"
 "encoding/json"
 "github.com/Elaina1911/EmbedStock/internal/store"
)

func TestWorkflow(t *testing.T){
 db,e:=store.Open(filepath.Join(t.TempDir(),"test.db"));if e!=nil {t.Fatal(e)};defer db.Close()
 h:=New(db)
 call:=func(method,path,body string,status int) string {
  t.Helper()
  r:=httptest.NewRequest(method,path,strings.NewReader(body))
  r.Header.Set("Content-Type","application/json")
  w:=httptest.NewRecorder();h.ServeHTTP(w,r)
  if w.Code!=status {t.Fatalf("%s %s: %d %s",method,path,w.Code,w.Body.String())}
  return w.Body.String()
 }
 call("POST","/api/locations",`{"code":"A01","name":"开发板"}`,200)
 call("POST","/api/locations",`{"code":"B01"}`,200)
 call("POST","/api/batch",`{"location_id":1,"names":["HPM5361","六轴传感器"]}`,200)
 var rows []struct{ID int64;Code string}
 if e=json.Unmarshal([]byte(call("GET","/api/search?q=hpm5361","",200)),&rows);e!=nil||len(rows)!=1||rows[0].Code!="A01" {t.Fatalf("search: %v %v",rows,e)}
 call("POST","/api/move",`{"item_id":1,"from":1,"to":2,"previous":{"mode":"presence"}}`,200)
 if !strings.Contains(call("GET","/api/search?q=HPM","",200),"B01"){t.Fatal("move not visible")}
 call("POST","/api/batch",`{"location_id":999,"names":["invalid"]}`,409)
 call("POST","/api/locations",`{"code":"A01"}`,409)
 call("POST","/api/batch",`{"location_id":1,"names":["  "]} `,400)
 call("POST","/api/batch",`{"location_id":1,"names":["A","B"],"quantity":5}`,400)
 call("POST","/api/batch",`{"location_id":1,"names":["A"],"quantity":0}`,400)
 call("POST","/api/batch",`{"location_id":1,"names":["A"],"quantity":-1}`,400)
 call("POST","/api/batch",`{"location_id":1,"names":["A"],"quantity":9007199254740992}`,400)
 call("POST","/api/batch",`{"location_id":1,"names":[""," 电阻 "],"quantity":5}`,200)
 var count, exact int
 e=db.QueryRow("SELECT count(*),sum(mode='exact' AND quantity=5) FROM stock").Scan(&count,&exact)
 if e!=nil||count!=3||exact!=1 {t.Fatalf("stock count=%d exact=%d err=%v",count,exact,e)}
}
