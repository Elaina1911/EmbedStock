package main

import (
 "flag"
 "database/sql"
 "fmt"
 _ "modernc.org/sqlite"
 "embed"
 "io/fs"
 "log"
 "net/http"
 "net"
 "net/url"
 "crypto/subtle"
 "strings"
 "os"
 "os/exec"
 "path/filepath"
 "runtime"
 "time"
 "github.com/Elaina1911/EmbedStock/internal/store"
 "github.com/Elaina1911/EmbedStock/internal/httpapi"
)

//go:embed web/*
var assets embed.FS

func main(){
 dir:=flag.String("data","", "inventory data directory")
 port:=flag.String("port","8080","local HTTP port")
 bind:=flag.String("bind","127.0.0.1","listen address; LAN requires EMBEDSTOCK_PASSWORD")
 restore:=flag.String("restore","","restore snapshot before starting; existing database must be absent")
 interactive:=flag.Bool("interactive",len(os.Args)==1,"show startup dialogs on Windows")
 flag.Parse()
 var confirm confirmMigration
 if runtime.GOOS=="windows" && *interactive {confirm=askMigration}
 if err:=serve(*dir,*port,*bind,*restore,confirm);err!=nil{
  if err==errCancelled{return}
  log.Print(err)
  if confirm!=nil {showStartupError(err)}
  os.Exit(1)
 }
}

func serve(dir,port,bind,restore string,confirm confirmMigration)error{
 password:=os.Getenv("EMBEDSTOCK_PASSWORD")
 if bind!="127.0.0.1" && len(password)<12 {return fmt.Errorf("LAN mode requires EMBEDSTOCK_PASSWORD of at least 12 characters")}
 addr:=net.JoinHostPort(bind,port)
 listener,e:=net.Listen("tcp",addr)
 if e!=nil {return fmt.Errorf("无法监听 %s。请检查是否已启动 EmbedStock，或端口被其他程序占用。\n%w",addr,e)}
 defer listener.Close()
 legacy:=""
 if dir=="" {
  exe,e:=os.Executable();if e!=nil {return e}
  dir=filepath.Join(filepath.Dir(exe),"data")
  if base,err:=os.UserConfigDir();err==nil {legacy=filepath.Join(base,"EmbedStock","inventory.db")}
 }
 if e=prepareData(dir,restore,legacy,confirm);e!=nil{return e}
 db,e:=store.Open(filepath.Join(dir,"inventory.db"));if e!=nil {return fmt.Errorf("无法打开库存目录 %s：%w",dir,e)}
 defer db.Close()
 web,e:=fs.Sub(assets,"web");if e!=nil {return e}
 mux:=http.NewServeMux()
 mux.Handle("/api/",httpapi.New(db))
 mux.Handle("/",http.FileServer(http.FS(web)))
 srv:=&http.Server{Addr:addr,Handler:accessHandler(mux,bind,password),ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:30*time.Second,IdleTimeout:60*time.Second}
 log.Printf("Data directory: %s",dir)
 log.Printf("EmbedStock: http://%s",srv.Addr)
 // Double-click launch only. Never open a browser for a configured server
 // or before we own the port (another process might be listening).
 if runtime.GOOS=="windows" && len(os.Args)==1 {
  go func(){
   if err:=exec.Command("rundll32.exe","url.dll,FileProtocolHandler","http://"+srv.Addr).Run();err!=nil{
    log.Printf("Open http://%s in your browser (%v)",srv.Addr,err)
   }
  }()
 }
 return srv.Serve(listener)
}

func localOnly(next http.Handler) http.Handler {return accessHandler(next,"127.0.0.1","")}
func accessHandler(next http.Handler,bind,password string) http.Handler {
 return http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
  host,_,err:=net.SplitHostPort(r.Host)
  if err!=nil{host=r.Host}
  ip:=net.ParseIP(strings.Trim(host,"[]"))
  if bind=="127.0.0.1" && !strings.EqualFold(host,"localhost")&&(ip==nil||!ip.IsLoopback()){
   http.Error(w,"invalid host",http.StatusForbidden);return
  }
  if origin:=r.Header.Get("Origin");origin!=""{
   u,e:=url.Parse(origin)
   if e!=nil||u.Scheme!="http"||!strings.EqualFold(u.Host,r.Host){
    http.Error(w,"invalid origin",http.StatusForbidden);return
   }
  }
  if r.Header.Get("Sec-Fetch-Site")=="cross-site"{
   http.Error(w,"cross-site request",http.StatusForbidden);return
  }
  if bind!="127.0.0.1"{
   user,pass,ok:=r.BasicAuth();if !ok||user!="embedstock"||subtle.ConstantTimeCompare([]byte(pass),[]byte(password))!=1{w.Header().Set("WWW-Authenticate",`Basic realm="EmbedStock"`);http.Error(w,"authentication required",401);return}
  }
  w.Header().Set("X-Content-Type-Options","nosniff")
  w.Header().Set("X-Frame-Options","DENY")
  next.ServeHTTP(w,r)
 })
}

func restoreSnapshot(source,dest string) error{
 if _,e:=os.Stat(dest);!os.IsNotExist(e){return fmt.Errorf("destination exists or inaccessible; move old database aside first")}
 if _,e:=os.Stat(source);e!=nil{return e}
 db,e:=sql.Open("sqlite",source);if e!=nil{return e};defer db.Close()
 var check string;var version int
 if e=db.QueryRow("PRAGMA integrity_check").Scan(&check);e!=nil||check!="ok"{return fmt.Errorf("invalid snapshot")}
 if e=db.QueryRow("PRAGMA user_version").Scan(&version);e!=nil||(version!=1&&version!=2){return fmt.Errorf("unsupported snapshot version")}
 if version==2 {
  var invalid int
  if e=db.QueryRow("SELECT count(*) FROM item_photos WHERE id<=0 OR item_id<=0 OR length(jpeg) NOT BETWEEN 1 AND 716800 OR length(thumbnail) NOT BETWEEN 1 AND 65536").Scan(&invalid);e!=nil||invalid!=0{return fmt.Errorf("invalid photo table")}
 }
 for _,table:=range []string{"items","locations","stock"}{var n int;if e=db.QueryRow("SELECT count(*) FROM "+table).Scan(&n);e!=nil{return e}}
 rows,e:=db.Query("PRAGMA foreign_key_check");if e!=nil{return e};bad:=rows.Next();e=rows.Err();rows.Close();if bad||e!=nil{return fmt.Errorf("invalid snapshot references")}
 tmp,e:=os.CreateTemp(filepath.Dir(dest),".restore-");if e!=nil{return e};path:=tmp.Name();tmp.Close();os.Remove(path);defer os.Remove(path)
 if _,e=db.Exec("VACUUM INTO ?",path);e!=nil{return e}
 return os.Link(path,dest)
}
