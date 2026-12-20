package httpapi
import("net/http/httptest";"testing";"os";"path/filepath";"github.com/Elaina1911/EmbedStock/internal/store")
func TestBackup(t *testing.T){
 dir:=t.TempDir()
 db,e:=store.Open(filepath.Join(dir,"live.db"));if e!=nil{t.Fatal(e)};defer db.Close()
 if _,e=db.Exec("INSERT INTO items(name) VALUES('HPM5361')");e!=nil{t.Fatal(e)}
 w:=httptest.NewRecorder();New(db).ServeHTTP(w,httptest.NewRequest("GET","/api/backup",nil))
 if w.Code!=200{t.Fatalf("backup: %d %s",w.Code,w.Body.String())}
 path:=filepath.Join(dir,"copy.db")
 if e=os.WriteFile(path,w.Body.Bytes(),0600);e!=nil{t.Fatal(e)}
 copy,e:=store.Open(path);if e!=nil{t.Fatal(e)};defer copy.Close()
 var name string
 if e=copy.QueryRow("SELECT name FROM items").Scan(&name);e!=nil||name!="HPM5361"{t.Fatalf("snapshot: %q %v",name,e)}
}
