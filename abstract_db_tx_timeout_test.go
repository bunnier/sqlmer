package sqlmer_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/bunnier/sqlmer"
	"github.com/bunnier/sqlmer/sqlite"
)

func TestTransactionTimeoutOnlyAppliesToPoolWait(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(":memory:", sqlmer.WithConnTimeout(30*time.Millisecond))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()
	db.Db.SetMaxOpenConns(1)
	if err := db.Db.Ping(); err != nil {
		t.Fatal(err)
	}
	first, err := db.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer first.Close()

	// 旧实现会一直等待，兜底回滚确保测试不会挂起。
	stop := time.AfterFunc(2*time.Second, func() { _ = first.Close() })
	defer stop.Stop()
	second, err := db.CreateTransaction()
	if err == nil {
		second.Close()
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("waiting for occupied connection returned %v, want deadline exceeded", err)
	}
	// 等待连接超时不能使已取得连接的事务失效。
	if n, ok, err := first.Scalar("SELECT 1"); err != nil || !ok || n != int64(1) {
		t.Fatalf("first transaction returned %v, %v, %v", n, ok, err)
	}
	if err := first.Commit(); err != nil {
		t.Fatal(err)
	}
	if n := db.Db.Stats().InUse; n != 0 {
		t.Fatalf("after commit, %d connections still in use", n)
	}
	next, err := db.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	if err := next.Rollback(); err != nil {
		t.Fatal(err)
	}
	if n := db.Db.Stats().InUse; n != 0 {
		t.Fatalf("after rollback, %d connections still in use", n)
	}
}
