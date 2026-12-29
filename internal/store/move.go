package store

import (
 "context"
 "database/sql"
 "errors"
)

// Move transfers a whole stock row when amount is nil, or a positive
// count for exact/estimated stock. Incompatible modes are never merged.
func Move(ctx context.Context, db *sql.DB, item, from, to int64, amount *int64, previous StockState) error {
 if !previous.Valid() { return ErrInvalidStock }
 if from == to { return errors.New("source equals destination") }
 tx, err := db.BeginTx(ctx,nil)
 if err != nil { return err }
 defer tx.Rollback()
 var mode, notes string
 var qty sql.NullInt64
 err = tx.QueryRowContext(ctx,"SELECT mode,quantity,notes FROM stock WHERE item_id=? AND location_id=? AND mode=? AND quantity IS ?",item,from,previous.Mode,previous.Quantity).Scan(&mode,&qty,&notes)
 if errors.Is(err,sql.ErrNoRows) {return ErrStockConflict}
 if err!=nil {return err}
 whole := amount == nil
 moved := qty
 if amount != nil {
  if !qty.Valid || *amount <= 0 || *amount > qty.Int64 { return errors.New("invalid move quantity") }
  moved.Int64 = *amount
  whole = *amount == qty.Int64
 }
 var dstMode,dstNotes string
 var dstQty sql.NullInt64
 err = tx.QueryRowContext(ctx,"SELECT mode,quantity,notes FROM stock WHERE item_id=? AND location_id=?",item,to).Scan(&dstMode,&dstQty,&dstNotes)
 switch {
 case errors.Is(err,sql.ErrNoRows):
  _,err = tx.ExecContext(ctx,"INSERT INTO stock(item_id,location_id,quantity,mode,notes) VALUES(?,?,?,?,?)",item,to,moved,mode,notes)
 case err != nil:
  return err
 default:
  if mode != dstMode { return errors.New("incompatible quantity modes") }
  if notes != "" && notes != dstNotes {
   if dstNotes != "" { dstNotes += "\n" }
   dstNotes += notes
  }
  if moved.Valid {
   if dstQty.Int64 > maxQuantity-moved.Int64 { return errors.New("quantity overflow") }
   dstQty.Int64 += moved.Int64
  }
  _,err = tx.ExecContext(ctx,"UPDATE stock SET quantity=?,notes=? WHERE item_id=? AND location_id=?",dstQty,dstNotes,item,to)
 }
 if err != nil { return err }
 if whole {
  _,err = tx.ExecContext(ctx,"DELETE FROM stock WHERE item_id=? AND location_id=?",item,from)
 } else {
  _,err = tx.ExecContext(ctx,"UPDATE stock SET quantity=? WHERE item_id=? AND location_id=?",qty.Int64-moved.Int64,item,from)
 }
 if err != nil { return err }
 return tx.Commit()
}
