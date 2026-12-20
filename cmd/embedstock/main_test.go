package main
import("net/http";"net/http/httptest";"testing";"path/filepath";"github.com/Elaina1911/EmbedStock/internal/store")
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

func TestRestore(t *testing.T){
 dir:=t.TempDir();source:=filepath.Join(dir,"source.db");dest:=filepath.Join(dir,"dest.db")
 db,e:=store.Open(source);if e!=nil{t.Fatal(e)}
 if _,e=db.Exec("INSERT INTO items(name) VALUES('HPM5361')");e!=nil{t.Fatal(e)};db.Close()
 if e=restoreSnapshot(source,dest);e!=nil{t.Fatal(e)}
 if e=restoreSnapshot(source,dest);e==nil{t.Fatal("overwrote destination")}
 copy,e:=store.Open(dest);if e!=nil{t.Fatal(e)};defer copy.Close()
 var name string;if e=copy.QueryRow("SELECT name FROM items").Scan(&name);e!=nil||name!="HPM5361"{t.Fatalf("%q %v",name,e)}
}
