package store

import (
	"context"
	"database/sql"
	"errors"
)

// Browser clients must be able to send the exact integer back on the next write.
const maxQuantity int64 = 1<<53 - 1

var (
	ErrStockConflict = errors.New("stock changed")
	ErrInvalidStock  = errors.New("invalid quantity mode")
)

type StockState struct {
	Mode     string `json:"mode"`
	Quantity *int64 `json:"quantity"`
}

func (s StockState) Valid() bool {
	return s.Mode == "presence" && s.Quantity == nil ||
		(s.Mode == "exact" || s.Mode == "estimated") && s.Quantity != nil && *s.Quantity > 0 && *s.Quantity <= maxQuantity
}

// ReplaceStock compares and writes in one SQLite statement. A nil next state
// removes the position, never the item or its photo. Editing cannot create stock.
func ReplaceStock(ctx context.Context, db *sql.DB, item, location int64, previous StockState, next *StockState) error {
	if item <= 0 || location <= 0 || !previous.Valid() || (next != nil && !next.Valid()) {
		return ErrInvalidStock
	}
	var res sql.Result
	var err error
	if next == nil {
		res, err = db.ExecContext(ctx, `DELETE FROM stock WHERE item_id=? AND location_id=? AND mode=? AND quantity IS ?`, item, location, previous.Mode, previous.Quantity)
	} else {
		res, err = db.ExecContext(ctx, `UPDATE stock SET mode=?,quantity=? WHERE item_id=? AND location_id=? AND mode=? AND quantity IS ?`, next.Mode, next.Quantity, item, location, previous.Mode, previous.Quantity)
	}
	return stockResult(res, err)
}

func stockResult(res sql.Result, err error) error {
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrStockConflict
	}
	return nil
}

// AdjustStock derives the result from the observed count. The conditional
// write rejects a stale observation, including an occupied destination.
func AdjustStock(ctx context.Context, db *sql.DB, item, location int64, previous StockState, action string, amount *int64) error {
	if item <= 0 || location <= 0 || (amount != nil && (*amount <= 0 || *amount > maxQuantity)) {
		return ErrInvalidStock
	}
	if action == "restock" && previous.Mode == "empty" && previous.Quantity == nil {
		mode := "presence"
		if amount != nil {
			mode = "exact"
		}
		return stockResult(db.ExecContext(ctx, `INSERT INTO stock(item_id,location_id,mode,quantity)
   SELECT ?,?,?,? WHERE EXISTS (SELECT 1 FROM items WHERE id=?) AND EXISTS (SELECT 1 FROM locations WHERE id=?)
   ON CONFLICT(item_id,location_id) DO NOTHING`, item, location, mode, amount, item, location))
	}
	if !previous.Valid() || previous.Quantity == nil || amount == nil {
		return ErrInvalidStock
	}
	qty := *previous.Quantity
	switch action {
	case "restock":
		if qty > maxQuantity-*amount {
			return ErrInvalidStock
		}
		qty += *amount
	case "use":
		if qty < *amount {
			return ErrInvalidStock
		}
		qty -= *amount
		if qty == 0 {
			return ReplaceStock(ctx, db, item, location, previous, nil)
		}
	default:
		return ErrInvalidStock
	}
	return ReplaceStock(ctx, db, item, location, previous, &StockState{Mode: previous.Mode, Quantity: &qty})
}
