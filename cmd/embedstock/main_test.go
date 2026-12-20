package main
import("net/http";"net/http/httptest";"testing")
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
