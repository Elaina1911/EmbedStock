package main

import (
 "flag"
 "embed"
 "io/fs"
 "log"
 "net/http"
 "os"
 "path/filepath"
 "time"
 "github.com/Elaina1911/EmbedStock/internal/store"
 "github.com/Elaina1911/EmbedStock/internal/httpapi"
)

//go:embed web/*
var assets embed.FS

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
 web,e:=fs.Sub(assets,"web");if e!=nil {log.Fatal(e)}
 mux:=http.NewServeMux()
 mux.Handle("/api/",httpapi.New(db))
 mux.Handle("/",http.FileServer(http.FS(web)))
 srv:=&http.Server{Addr:"127.0.0.1:"+*port,Handler:mux,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:30*time.Second,IdleTimeout:60*time.Second}
 log.Printf("EmbedStock: http://%s",srv.Addr)
 log.Fatal(srv.ListenAndServe())
}
