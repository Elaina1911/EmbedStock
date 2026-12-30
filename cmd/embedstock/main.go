package main

import (
 "context"
 "flag"
 "database/sql"
 "fmt"
 _ "modernc.org/sqlite"
 "embed"
 "io/fs"
 "log"
 "net/http"
 "net"
 "os"
 "path/filepath"
 "runtime"
 "time"
 "github.com/Elaina1911/EmbedStock/internal/store"
 "github.com/Elaina1911/EmbedStock/internal/httpapi"
)

//go:embed web/*
var assets embed.FS

// Log output has somewhere to go: a terminal, a redirect or, on Windows, a
// windowless launch whose log file is set up in serve.
var consoleAttached = attachConsole()

func main(){
 dir:=flag.String("data","", "inventory data directory")
 port:=flag.String("port","8080","local HTTP port")
 lan:=flag.Bool("lan",false,"turn on phone access for paired devices on the private LAN and print the pairing link")
 restore:=flag.String("restore","","restore snapshot before starting; existing database must be absent")
 interactive:=flag.Bool("interactive",len(os.Args)==1,"show startup dialogs on Windows")
 window:=flag.Bool("window",runtime.GOOS=="windows" && len(os.Args)==1,"run until the Windows desktop window is closed")
 flag.Parse()
 var confirm confirmMigration
 if runtime.GOOS=="windows" && *interactive {confirm=askMigration}
 var desktop desktopWindow
 if *window {desktop=runWindow}
 if err:=serve(*dir,*port,*restore,*lan,confirm,desktop);err!=nil{
  if err==errCancelled{return}
  log.Print(err)
  // Without a console the message would be lost, so always show it.
  if confirm!=nil || !consoleAttached {showStartupError(err)}
  os.Exit(1)
 }
}

type desktopWindow func(context.Context,string) error

func serve(dir,port,restore string,lan bool,confirm confirmMigration,desktop desktopWindow)error{
 // The loopback port doubles as the single-instance lock. Take it before
 // touching any data, and keep it for the life of the process.
 addr:=net.JoinHostPort("127.0.0.1",port)
 listener,e:=net.Listen("tcp4",addr)
 if e!=nil {return fmt.Errorf("无法监听 %s。若已打开 EmbedStock，请切换到已有窗口。若旧版还在运行，请在旧版页面左下角点击“退出程序”。也可能是其他程序占用了该端口。\n%w",addr,e)}
 defer listener.Close()
 legacy:=""
 if dir=="" {
  exe,e:=os.Executable();if e!=nil {return e}
  dir=filepath.Join(filepath.Dir(exe),"data")
  if base,err:=os.UserConfigDir();err==nil {legacy=filepath.Join(base,"EmbedStock","inventory.db")}
 }
 if e=prepareData(dir,restore,legacy,confirm);e!=nil{return e}
 if !consoleAttached {
  if f,err:=os.OpenFile(filepath.Join(dir,"embedstock.log"),os.O_CREATE|os.O_WRONLY|os.O_APPEND,0600);err==nil {log.SetOutput(f)}
 }
 db,e:=store.Open(filepath.Join(dir,"inventory.db"));if e!=nil {return fmt.Errorf("无法打开库存目录 %s：%w",dir,e)}
 defer db.Close()
 web,e:=fs.Sub(assets,"web");if e!=nil {return e}
 app:=http.NewServeMux()
 app.Handle("/api/",httpapi.New(db))
 app.Handle("/",http.FileServer(http.FS(web)))
 access,e:=openPhoneAccess(dir,port,app,lanAddresses);if e!=nil {return e}
 if lan {if e=access.set(true);e!=nil {return e}}
 defer access.close()
 ctx,stop:=context.WithCancel(context.Background())
 defer stop()
 go access.watch(ctx)
 // Quitting exists only on the loopback listener: phones cannot stop the
 // program, and the request must not arrive from another website.
 quit:=make(chan struct{},1)
 local:=http.NewServeMux()
 local.Handle("/api/access",access)
 local.HandleFunc("/api/quit",func(w http.ResponseWriter,r *http.Request){
  if r.Method!=http.MethodPost {w.Header().Set("Allow","POST");http.Error(w,"method not allowed",http.StatusMethodNotAllowed);return}
  w.Header().Set("Content-Type","application/json; charset=utf-8")
  w.Write([]byte(`{"ok":true}`))
  select {case quit<-struct{}{}:default:}
 })
 local.Handle("/",app)
 log.Printf("Data directory: %s",dir)
 log.Printf("EmbedStock: http://%s",addr)
 // The pairing link is a long-lived secret. Print it only on request.
 if status:=access.status();lan {
  for _,link:=range status.Links {log.Printf("Phone pairing link: %s",link)}
  if len(status.Links)==0 {log.Printf("Phone access is on, but no private network address is available yet. Read the pairing link later from http://%s/api/access",addr)}
 } else if status.Enabled {
  log.Printf("Phone access is on for paired devices (%d private network address(es))",len(status.Links))
 }
 srv:=newServer(localOnly(local))
 stopped:=make(chan error,1)
 go func(){stopped<-srv.Serve(listener)}()
 // Only the native window owns the desktop lifetime. Page refreshes,
 // browser tabs and paired phones are independent HTTP clients.
 var closed chan error
 if desktop!=nil {
  closed=make(chan error,1)
  go func(){closed<-desktop(ctx,"http://"+listener.Addr().String())}()
 }
 var result error
 select {
 case result=<-stopped:
 case result=<-closed:
  closed=nil
 case <-quit:
 }
 stop()
 shutdown,cancel:=context.WithTimeout(context.Background(),3*time.Second)
 defer cancel()
 if err:=srv.Shutdown(shutdown);err!=nil {
  log.Printf("Local shutdown: %v",err)
  srv.Close()
 }
 if closed!=nil {
  select {
  case err:=<-closed:
   if result==nil {result=err}
  case <-shutdown.Done():
   log.Printf("Window shutdown: %v",shutdown.Err())
  }
 }
 return result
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
