package httpapi

import (
 "database/sql"
 "net/http"
 "strconv"
 "strings"
 "github.com/Elaina1911/EmbedStock/internal/store"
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
  var p struct{ItemID int64 `json:"item_id"`;LocationID int64 `json:"location_id"`;store.StockState;Previous store.StockState}
  if !decode(w,r,&p){return}
  stockReply(w,store.ReplaceStock(r.Context(),db,p.ItemID,p.LocationID,p.Previous,&p.StockState))
 })
 m.HandleFunc("POST /api/stock/adjust",func(w http.ResponseWriter,r *http.Request){
  var p struct{ItemID int64 `json:"item_id"`;LocationID int64 `json:"location_id"`;Action string;Amount *int64;Previous store.StockState}
  if !decode(w,r,&p){return}
  stockReply(w,store.AdjustStock(r.Context(),db,p.ItemID,p.LocationID,p.Previous,p.Action,p.Amount))
 })
 m.HandleFunc("DELETE /api/stock/{item}/{location}",func(w http.ResponseWriter,r *http.Request){
  var p struct{Previous store.StockState}
  if !decode(w,r,&p){return}
  item,err:=strconv.ParseInt(r.PathValue("item"),10,64)
  loc,locErr:=strconv.ParseInt(r.PathValue("location"),10,64)
  if err!=nil||locErr!=nil {fail(w,400,"invalid id");return}
  stockReply(w,store.ReplaceStock(r.Context(),db,item,loc,p.Previous,nil))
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
func stockReply(w http.ResponseWriter,err error){
 switch err {
 case nil: reply(w,map[string]bool{"ok":true})
 case store.ErrStockConflict: fail(w,409,err.Error())
 case store.ErrInvalidStock: fail(w,400,err.Error())
 default: fail(w,500,"stock update failed")
 }
}
func changed(w http.ResponseWriter,res sql.Result,e error){
 if e!=nil{fail(w,409,"operation conflicts with existing data");return}
 n,e:=res.RowsAffected();if e!=nil{fail(w,500,"operation failed");return}
 if n==0{fail(w,404,"not found");return}
 reply(w,map[string]bool{"ok":true})
}
