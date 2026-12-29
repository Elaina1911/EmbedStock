package httpapi

import (
 "database/sql"
 "encoding/json"
 "io"
 "net/http"
 "strconv"
 "strings"
 "github.com/Elaina1911/EmbedStock/internal/store"
)

func reply(w http.ResponseWriter, v any) {
 w.Header().Set("Content-Type","application/json; charset=utf-8")
 json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter,status int,msg string) {
 w.Header().Set("Content-Type","application/json; charset=utf-8")
 w.WriteHeader(status)
 json.NewEncoder(w).Encode(map[string]string{"error":msg})
}
func decode(w http.ResponseWriter,r *http.Request,v any) bool {
 if strings.Split(r.Header.Get("Content-Type"),";")[0]!="application/json" {fail(w,415,"JSON required");return false}
 d:=json.NewDecoder(http.MaxBytesReader(w,r.Body,1<<20))
 d.DisallowUnknownFields()
 if d.Decode(v)!=nil || d.Decode(new(any))!=io.EOF {fail(w,400,"invalid JSON");return false}
 return true
}
func New(db *sql.DB) http.Handler {
 m:=http.NewServeMux()
 m.HandleFunc("GET /api/locations",func(w http.ResponseWriter,r *http.Request){
  rows,e:=db.QueryContext(r.Context(),"SELECT id,code,name,parent_id,notes FROM locations ORDER BY code")
  if e!=nil {fail(w,500,"query failed");return};defer rows.Close()
  out:=[]map[string]any{}
  for rows.Next(){var id int64;var code,name,notes string;var parent *int64
   if rows.Scan(&id,&code,&name,&parent,&notes)!=nil {fail(w,500,"query failed");return}
   out=append(out,map[string]any{"id":id,"code":code,"name":name,"parent_id":parent,"notes":notes})
  }
  if rows.Err()!=nil {fail(w,500,"query failed");return};reply(w,out)
 })
 m.HandleFunc("POST /api/locations",func(w http.ResponseWriter,r *http.Request){
  var p struct{Code string;Name string;ParentID *int64 `json:"parent_id"`;Notes string}
  if !decode(w,r,&p){return};p.Code=strings.TrimSpace(p.Code)
  if p.Code=="" {fail(w,400,"code required");return}
  res,e:=db.ExecContext(r.Context(),"INSERT INTO locations(code,name,parent_id,notes) VALUES(?,?,?,?)",p.Code,p.Name,p.ParentID,p.Notes)
  if e!=nil {fail(w,409,"location could not be created");return}
  id,e:=res.LastInsertId();if e!=nil {fail(w,500,"insert failed");return};reply(w,map[string]int64{"id":id})
 })
 m.HandleFunc("POST /api/batch",func(w http.ResponseWriter,r *http.Request){
  var p struct{LocationID int64 `json:"location_id"`;Names []string;Quantity *int64;Photo []byte}
  if !decode(w,r,&p){return}
  if p.LocationID<=0||len(p.Names)==0||len(p.Names)>1000 {fail(w,400,"invalid batch");return}
  var photo *store.Photo
  if p.Photo!=nil {
   var err error
   photo,err=parsePhoto(p.Photo)
   if err!=nil{fail(w,400,"invalid photo");return}
  }
  n,e:=store.BatchAdd(r.Context(),db,p.LocationID,p.Names,p.Quantity,photo)
  if e==store.ErrInvalidBatch {fail(w,400,"invalid batch");return}
  if e!=nil {fail(w,409,"batch failed");return};reply(w,map[string]int{"count":n})
 })
 m.HandleFunc("GET /api/search",func(w http.ResponseWriter,r *http.Request){
  q:=strings.TrimSpace(r.URL.Query().Get("q"))
  loc:=r.URL.Query().Get("location")
  scope:=r.URL.Query().Get("scope")
  if scope=="" {scope="stock"}
  if scope!="stock" && scope!="empty" && scope!="all" {fail(w,400,"invalid scope");return}
  var item int64
  if id:=r.URL.Query().Get("item_id");id!=""{
   var err error
   item,err=strconv.ParseInt(id,10,64)
   if err!=nil||item<=0{fail(w,400,"invalid id");return}
  }
  // Limit suggested item IDs before joining positions so totals stay complete.
  where:="1"
  args:=[]any{scope,loc,q}
  if term:=strings.TrimSpace(r.URL.Query().Get("suggest"));term!="" {
   if item!=0 || loc!="" || q!="" {fail(w,400,"invalid suggestion filters");return}
   where=`i.id IN (SELECT id FROM items WHERE instr(lower(name),lower(?4))>0 OR instr(lower(model),lower(?4))>0
    ORDER BY (name=?4 COLLATE NOCASE OR model=?4 COLLATE NOCASE) DESC,name,id LIMIT 8)`
   args=append(args,term)
  } else if item!=0 {
   where="i.id=?4"
   args=append(args,item)
  }
  rows,e:=db.QueryContext(r.Context(),`SELECT i.id,i.name,i.model,i.category,i.tags,i.specs,i.notes,i.unit,coalesce(s.location_id,0),coalesce(l.code,''),s.quantity,coalesce(s.mode,'empty'),coalesce(p.id,0)
  FROM items i LEFT JOIN stock s ON s.item_id=i.id LEFT JOIN locations l ON l.id=s.location_id
  LEFT JOIN item_photos p ON p.item_id=i.id
  WHERE `+where+`
  AND (?1='all' OR (?1='empty' AND s.item_id IS NULL) OR (?1='stock' AND s.item_id IS NOT NULL))
  AND (?2='' OR CAST(l.id AS TEXT)=?2)
  AND (?3='' OR instr(lower(i.name||' '||i.model||' '||i.category||' '||i.tags||' '||i.specs||' '||i.notes||' '||coalesce(l.code,'')||' '||coalesce(l.name,'')),lower(?3))>0)
  ORDER BY i.name,i.id,l.code`,args...)
  if e!=nil {fail(w,500,"query failed");return};defer rows.Close()
  out:=[]map[string]any{}
  for rows.Next(){var id,lid,photo int64;var name,model,category,tags,specs,notes,unit,code,mode string;var qty *int64
   if rows.Scan(&id,&name,&model,&category,&tags,&specs,&notes,&unit,&lid,&code,&qty,&mode,&photo)!=nil {fail(w,500,"query failed");return}
   out=append(out,map[string]any{"id":id,"name":name,"model":model,"category":category,"tags":tags,"specs":specs,"notes":notes,"unit":unit,"location_id":lid,"code":code,"quantity":qty,"mode":mode,"photo_id":photo})
  }
  if rows.Err()!=nil {fail(w,500,"query failed");return};reply(w,out)
 })
 m.HandleFunc("POST /api/move",func(w http.ResponseWriter,r *http.Request){
  var p struct{ItemID int64 `json:"item_id"`;From int64;To int64;Amount *int64;Previous store.StockState}
  if !decode(w,r,&p){return}
  e:=store.Move(r.Context(),db,p.ItemID,p.From,p.To,p.Amount,p.Previous)
  if e!=nil && e!=store.ErrStockConflict && e!=store.ErrInvalidStock {fail(w,409,"move failed");return}
  stockReply(w,e)
 })
 editRoutes(m,db)
 photoRoutes(m,db)
 backupRoutes(m,db)
 aiRoutes(m,db)
 return m
}
