package store

import (
	"context"
	"path/filepath"
	"testing"
)

func TestCompetingAdjustments(t *testing.T) {
	db, err := Open(filepath.Join(t.TempDir(), "stock.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err = db.Exec("INSERT INTO locations(code) VALUES('A'); INSERT INTO items(name) VALUES('CH340C')"); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	for _, tc := range []struct {
		mode, action          string
		before, amount, after int64
	}{
		{"empty", "restock", 0, 10, 10},
		{"exact", "restock", 10, 2, 12},
		{"exact", "use", 12, 3, 9},
		{"exact", "use", 9, 9, 0},
	} {
		state := StockState{Mode: tc.mode}
		if tc.before != 0 {
			state.Quantity = &tc.before
		}
		start := make(chan struct{})
		results := make(chan error, 2)
		for range 2 {
			go func() { <-start; results <- AdjustStock(ctx, db, 1, 1, state, tc.action, &tc.amount) }()
		}
		close(start)
		first, second := <-results, <-results
		if !(first == nil && second == ErrStockConflict || second == nil && first == ErrStockConflict) {
			t.Fatalf("%+v: expected one write and one conflict, got %v / %v", tc, first, second)
		}
		var got int64
		if err = db.QueryRow("SELECT coalesce(sum(quantity),0) FROM stock").Scan(&got); err != nil || got != tc.after {
			t.Fatalf("%+v: quantity %d, %v", tc, got, err)
		}
	}
}
