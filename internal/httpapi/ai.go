package httpapi
import("database/sql";"net/http";"strings";"encoding/json")
type aiItem struct{
 ID int64 `json:"id"`
 Name string `json:"name"`
 Model string `json:"model"`
 Category string `json:"category"`
 Tags string `json:"tags"`
 Specs string `json:"specs"`
 Notes string `json:"notes"`
 Unit string `json:"unit"`
}
type aiPack struct{
 Version int `json:"version"`
 Items []aiItem `json:"items"`
 Instructions string `json:"instructions,omitempty"`
}
func aiRoutes(m *http.ServeMux,db *sql.DB){
 m.HandleFunc("GET /api/ai/export",func(w http.ResponseWriter,r *http.Request){
 rows,e:=db.QueryContext(r.Context(),"SELECT id,name,model,category,tags,specs,notes,unit FROM items ORDER BY id");if e!=nil{fail(w,500,"export failed");return};defer rows.Close()
 p:=aiPack{Version:1,Items:[]aiItem{},Instructions:"保留 id 和 name；仅补充空白字段；规格可包含厂商、参数及原厂资料链接；不确定则留空；返回相同 JSON 格式。"}
 for rows.Next(){var s aiItem;if rows.Scan(&s.ID,&s.Name,&s.Model,&s.Category,&s.Tags,&s.Specs,&s.Notes,&s.Unit)!=nil{fail(w,500,"export failed");return};p.Items=append(p.Items,s)}
 if rows.Err()!=nil{fail(w,500,"export failed");return}
 w.Header().Set("Content-Disposition","attachment; filename=EmbedStock-AI.json");w.Header().Set("Cache-Control","no-store");reply(w,p)
 })
 m.HandleFunc("POST /api/ai/import",func(w http.ResponseWriter,r *http.Request){
 var p aiPack
 if !decode(w,r,&p){return}
 if p.Version!=1||len(p.Items)>10000{fail(w,400,"invalid AI pack");return}
 tx,e:=db.BeginTx(r.Context(),nil);if e!=nil{fail(w,500,"import failed");return};defer tx.Rollback()
 seen:=map[int64]bool{};changes:=[]map[string]any{}
 for _,s:=range p.Items{
 if seen[s.ID]||s.ID<=0{fail(w,400,"duplicate or invalid ID");return};seen[s.ID]=true
 var old aiItem
 e=tx.QueryRowContext(r.Context(),"SELECT id,name,model,category,tags,specs,notes,unit FROM items WHERE id=?",s.ID).Scan(&old.ID,&old.Name,&old.Model,&old.Category,&old.Tags,&old.Specs,&old.Notes,&old.Unit)
 if e!=nil||old.Name!=s.Name{fail(w,409,"item identity changed or missing");return}
 for _,f:=range []struct{key,old,new string}{{"model",old.Model,s.Model},{"category",old.Category,s.Category},{"tags",old.Tags,s.Tags},{"specs",old.Specs,s.Specs},{"notes",old.Notes,s.Notes},{"unit",old.Unit,s.Unit}}{
 if strings.TrimSpace(f.old)!=""||strings.TrimSpace(f.new)==""{continue}
 if _,e=tx.ExecContext(r.Context(),"UPDATE items SET "+f.key+"=? WHERE id=?",strings.TrimSpace(f.new),s.ID);e!=nil{fail(w,500,"import failed");return}
 changes=append(changes,map[string]any{"id":s.ID,"name":s.Name,"field":f.key,"value":strings.TrimSpace(f.new)})
 }
 }
 if r.URL.Query().Get("apply")=="1"{if e=tx.Commit();e!=nil{fail(w,500,"commit failed");return}}
 w.Header().Set("Content-Type","application/json");json.NewEncoder(w).Encode(map[string]any{"changes":changes})
 })
}
