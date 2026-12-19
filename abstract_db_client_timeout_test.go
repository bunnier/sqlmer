package sqlmer_test

import (
	"context"
	"runtime"
	"sync"
	"testing"

	"github.com/bunnier/sqlmer"
	"github.com/bunnier/sqlmer/sqlen"
	"github.com/bunnier/sqlmer/sqlite"
)

// 借用实际 SQLite 执行器，记录查询收到的上下文。
type queryContextRecorder struct {
	sqlen.EnhancedDbExer
	ctx context.Context
}

func (r *queryContextRecorder) EnhancedQueryContext(ctx context.Context, q string, args ...any) (*sqlen.EnhanceRows, error) {
	r.ctx = ctx
	return r.EnhancedDbExer.EnhancedQueryContext(ctx, q, args...)
}

func (r *queryContextRecorder) EnhancedQueryRowContext(ctx context.Context, q string, args ...any) *sqlen.EnhanceRow {
	r.ctx = ctx
	return r.EnhancedDbExer.EnhancedQueryRowContext(ctx, q, args...)
}

func TestQueryTimeoutLifetime(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()
	rec := &queryContextRecorder{EnhancedDbExer: db.Exer}
	db.Exer = rec
	ex := sqlmer.Extend(db)
	check := func() {
		t.Helper()
		if err := rec.ctx.Err(); err != context.Canceled {
			t.Errorf("internal timeout still active after query completed: %v", err)
		}
	}
	row := ex.MustRow("SELECT 1")
	var n int
	if err := row.Scan(&n); err != nil || n != 1 {
		t.Fatalf("row.Scan = %d, %v", n, err)
	}
	check()

	rows := ex.MustRows("SELECT 1")
	if !rows.Next() || rows.Next() || rows.Err() != nil {
		t.Fatalf("failed to read through EOF: %v", rows.Err())
	}
	check()

	rows, err = db.Rows("SELECT 1")
	if err != nil {
		t.Fatal(err)
	}
	err = rows.Close()
	runtime.Gosched()
	if err != nil || rows.Err() != nil {
		t.Fatalf("rows.Close = %v, rows.Err = %v", err, rows.Err())
	}
	check()

	if _, err := db.Row("SELECT FROM"); err == nil {
		t.Fatal("missing query error")
	}
	check()
	if _, err := db.Rows("SELECT FROM"); err == nil {
		t.Fatal("missing query error")
	}
	check()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := ex.MustRowsContext(ctx, "SELECT 1").Close(); err != nil || ctx.Err() != nil {
		t.Fatalf("rows.Close = %v, caller context = %v", err, ctx.Err())
	}
}

func TestTransactionClosesRowsDuringFinalNext(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()
	tx, err := db.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Close()

	for i := 0; i < 64; i++ {
		rows, err := tx.Rows("SELECT 1 WHERE 0")
		if err != nil {
			t.Fatal(err)
		}
		var wg sync.WaitGroup
		var next bool
		var inner sqlmer.TransactionKeeper
		wg.Go(func() { next = rows.Next() })
		wg.Go(func() { inner, err = tx.CreateTransaction() })
		wg.Wait()
		if err != nil {
			t.Fatal(err)
		}
		if next || rows.Err() != nil {
			t.Fatalf("expected clean EOF, got %v", rows.Err())
		}
		if err := inner.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
