package main

import (
 "flag"
 "log"
 "net/http"
 "os"
 "path/filepath"
 "time"
 "github.com/Elaina1911/EmbedStock/internal/store"
 "github.com/Elaina1911/EmbedStock/internal/httpapi"
)

func main(){
 dir:=flag.String("data","", "inventory data directory")
 port:=flag.String("port","8080","local HTTP port")
 flag.Parse()
 if *dir=="" {
  base,e:=os.UserConfigDir();if e!=nil {log.Fatal(e)}
  *dir=filepath.Join(base,"EmbedStock")
 }
 if e:=os.MkdirAll(*dir,0700);e!=nil {log.Fatal(e)}
 db,e:=store.Open(filepath.Join(*dir,"inventory.db"));if e!=nil {log.Fatal(e)}
 defer db.Close()
 srv:=&http.Server{Addr:"127.0.0.1:"+*port,Handler:httpapi.New(db),ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:30*time.Second,IdleTimeout:60*time.Second}
 log.Printf("EmbedStock: http://%s",srv.Addr)
 log.Fatal(srv.ListenAndServe())
}
