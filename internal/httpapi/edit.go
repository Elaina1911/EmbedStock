package httpapi

import (
 "database/sql"
 "net/http"
 "strconv"
 "strings"
)

func editRoutes(m *http.ServeMux,db *sql.DB){
 m.HandleFunc("PUT /api/locations/{id}",func(w http.ResponseWriter,r *http.Request){
  var p struct{Code,Name,Notes string;ParentID *int64 `json:"parent_id"`}
  if !decode(w,r,&p){return}
  p.Code=strings.TrimSpace(p.Code);if p.Code==""{fail(w,400,"code required");return}
  res,e:=db.ExecContext(r.Context(),"UPDATE locations SET code=?,name=?,notes=?,parent_id=? WHERE id=?",p.Code,p.Name,p.Notes,p.ParentID,r.PathValue("id"))
  changed(w,res,e)
 })
 m.HandleFunc("PUT /api/items/{id}",func(w http.ResponseWriter,r *http.Request){
  id,e:=strconv.ParseInt(r.PathValue("id"),10,64);if e!=nil||id<=0{fail(w,400,"invalid id");return}
  var p struct{Name,Model,Category,Tags,Specs,Notes,Unit string}
  if !decode(w,r,&p){return};p.Name=strings.TrimSpace(p.Name)
  if p.Name==""{fail(w,400,"name required");return}
  res,e:=db.ExecContext(r.Context(),"UPDATE items SET name=?,model=?,category=?,tags=?,specs=?,notes=?,unit=? WHERE id=?",p.Name,p.Model,p.Category,p.Tags,p.Specs,p.Notes,p.Unit,id)
  changed(w,res,e)
 })
 m.HandleFunc("PUT /api/stock",func(w http.ResponseWriter,r *http.Request){
  var p struct{ItemID int64 `json:"item_id"`;LocationID int64 `json:"location_id"`;Mode string;Quantity *int64}
  if !decode(w,r,&p){return}
  if !(p.Mode=="presence"&&p.Quantity==nil || (p.Mode=="exact"||p.Mode=="estimated")&&p.Quantity!=nil&&*p.Quantity>0){fail(w,400,"invalid quantity mode");return}
  res,e:=db.ExecContext(r.Context(),"INSERT INTO stock(item_id,location_id,mode,quantity) VALUES(?,?,?,?) ON CONFLICT(item_id,location_id) DO UPDATE SET mode=excluded.mode,quantity=excluded.quantity",p.ItemID,p.LocationID,p.Mode,p.Quantity)
  changed(w,res,e)
 })
 m.HandleFunc("DELETE /api/stock/{item}/{location}",func(w http.ResponseWriter,r *http.Request){
  res,e:=db.ExecContext(r.Context(),"DELETE FROM stock WHERE item_id=? AND location_id=?",r.PathValue("item"),r.PathValue("location"))
  changed(w,res,e)
 })
 m.HandleFunc("DELETE /api/items/{id}",func(w http.ResponseWriter,r *http.Request){
  res,e:=db.ExecContext(r.Context(),"DELETE FROM items WHERE id=?",r.PathValue("id"))
  changed(w,res,e)
 })
 m.HandleFunc("DELETE /api/locations/{id}",func(w http.ResponseWriter,r *http.Request){
  res,e:=db.ExecContext(r.Context(),"DELETE FROM locations WHERE id=?",r.PathValue("id"))
  changed(w,res,e)
 })
}
func changed(w http.ResponseWriter,res sql.Result,e error){
 if e!=nil{fail(w,409,"operation conflicts with existing data");return}
 n,e:=res.RowsAffected();if e!=nil{fail(w,500,"operation failed");return}
 if n==0{fail(w,404,"not found");return}
 reply(w,map[string]bool{"ok":true})
}
