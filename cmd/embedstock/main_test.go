package main
import("net";"net/http";"net/http/httptest";"testing";"path/filepath";"time";"github.com/Elaina1911/EmbedStock/internal/store")
func TestLocalOnly(t *testing.T){
 h:=localOnly(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){w.WriteHeader(204)}))
 for _,c:=range []struct{host,origin,site string;want int}{
 {"127.0.0.1:8080","","",204},
 {"localhost:8080","http://localhost:8080","same-origin",204},
 {"evil.example:8080","","",403},
 {"localhost:8080","https://evil.example","cross-site",403},
 {"localhost:8080","","cross-site",403},
 }{
 r:=httptest.NewRequest("GET","http://"+c.host+"/",nil)
 r.Header.Set("Origin",c.origin);r.Header.Set("Sec-Fetch-Site",c.site)
 w:=httptest.NewRecorder();h.ServeHTTP(w,r)
 if w.Code!=c.want{t.Errorf("%+v got %d",c,w.Code)}
 }
}

func TestQuit(t *testing.T){
 dir:=t.TempDir();port:=freePort(t)
 stopped:=make(chan error,1)
 go func(){stopped<-serve(dir,port,"",false,nil,nil)}()
 client:=&http.Client{Timeout:2*time.Second}
 addr:="http://127.0.0.1:"+port
 var resp *http.Response
 var err error
 for deadline:=time.Now().Add(5*time.Second);time.Now().Before(deadline);time.Sleep(20*time.Millisecond){
  if resp,err=client.Get(addr+"/api/locations");err==nil {break}
 }
 if err!=nil {t.Fatal("server did not start: ",err)}
 resp.Body.Close()
 if r,e:=client.Get(addr+"/api/quit");e!=nil||r.StatusCode!=http.StatusMethodNotAllowed {
  t.Fatalf("GET /api/quit got %v %v",r,e)
 } else {r.Body.Close()}
 req,_:=http.NewRequest("POST",addr+"/api/quit",nil)
 if r,e:=client.Do(req);e!=nil {t.Fatal(e)} else {
  if r.StatusCode!=http.StatusOK {t.Fatal("quit got ",r.StatusCode)}
  r.Body.Close()
 }
 select {
 case err:=<-stopped:
  if err!=nil {t.Fatal(err)}
 case <-time.After(5*time.Second):
  t.Fatal("server did not stop")
 }
 l,e:=net.Listen("tcp4","127.0.0.1:"+port)
 if e!=nil {t.Fatal("port still bound: ",e)}
 l.Close()
 db,e:=store.Open(filepath.Join(dir,"inventory.db"))
 if e!=nil {t.Fatal("database not closed cleanly: ",e)}
 db.Close()
}

func TestRestore(t *testing.T){
 dir:=t.TempDir();source:=filepath.Join(dir,"source.db");dest:=filepath.Join(dir,"dest.db")
 db,e:=store.Open(source);if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO items(name) VALUES('HPM5361')");e!=nil{t.Fatal(e)};db.Close()
 if e=restoreSnapshot(source,dest);e!=nil{t.Fatal(e)}
 if e=restoreSnapshot(source,dest);e==nil{t.Fatal("overwrote destination")}
 copy,e:=store.Open(dest);if e!=nil{t.Fatal(e)};defer copy.Close()
 var name string;if e=copy.QueryRow("SELECT name FROM items").Scan(&name);e!=nil||name!="HPM5361"{t.Fatalf("%q %v",name,e)}
}
