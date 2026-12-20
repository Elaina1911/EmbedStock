package httpapi

import (
 "database/sql"
 "net/http"
 "os"
 "path/filepath"
 "time"
)

func backupRoutes(m *http.ServeMux,db *sql.DB){
 m.HandleFunc("GET /api/backup",func(w http.ResponseWriter,r *http.Request){
  dir,e:=os.MkdirTemp("","embedstock-backup-");if e!=nil{fail(w,500,"backup failed");return}
  defer os.RemoveAll(dir)
  path:=filepath.Join(dir,"inventory.db")
  if _,e=db.ExecContext(r.Context(),"VACUUM INTO ?",path);e!=nil{fail(w,500,"backup failed");return}
  w.Header().Set("Content-Disposition",`attachment; filename="EmbedStock-`+time.Now().Format("20060102-150405")+`.db"`)
  w.Header().Set("Content-Type","application/octet-stream")
  w.Header().Set("Cache-Control","no-store")
  http.ServeFile(w,r,path)
 })
}
