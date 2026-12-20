package httpapi
import("testing";"net/http/httptest";"strings";"path/filepath";"github.com/Elaina1911/EmbedStock/internal/store")
func TestAIImport(t *testing.T){
 db,e:=store.Open(filepath.Join(t.TempDir(),"test.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 if _,e=db.Exec("INSERT INTO items(id,name,model) VALUES(1,'MCU','HPM5361')");e!=nil{t.Fatal(e)}
 h:=New(db)
 body:=`{"version":1,"items":[{"id":1,"name":"MCU","model":"wrong","category":"MCU"}]}`
 for _,path:=range []string{"/api/ai/import","/api/ai/import?apply=1"}{
 r:=httptest.NewRequest("POST",path,strings.NewReader(body));r.Header.Set("Content-Type","application/json")
 w:=httptest.NewRecorder();h.ServeHTTP(w,r);if w.Code!=200{t.Fatalf("%d %s",w.Code,w.Body.String())}
 var model,category string
 if e=db.QueryRow("SELECT model,category FROM items WHERE id=1").Scan(&model,&category);e!=nil{t.Fatal(e)}
 want:="";if strings.Contains(path,"apply"){want="MCU"}
 if model!="HPM5361"||category!=want{t.Fatalf("unexpected %q %q",model,category)}
 }
}
