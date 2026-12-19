package sqlmer_test

import (
	"errors"
	"testing"

	"github.com/bunnier/sqlmer"
)

func TestNestedTransactionHandles(t *testing.T) {
	db := newSqliteDbClientForAbstractDbTest(t)
	outer, err := db.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer outer.Close()
	inner, err := outer.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer inner.Close()

	if err := outer.Commit(); !errors.Is(err, sqlmer.ErrTran) {
		t.Errorf("outer.Commit() with active child = %v, want ErrTran", err)
	}
	if _, err := outer.Get("SELECT 1"); !errors.Is(err, sqlmer.ErrTran) {
		t.Errorf("outer.Get() with active child = %v, want ErrTran", err)
	}
	if err := inner.Commit(); err != nil {
		t.Fatal(err)
	}
	if _, err := inner.Execute("DELETE FROM go_TypeTest"); !errors.Is(err, sqlmer.ErrTran) {
		t.Errorf("Execute() after inner commit = %v, want ErrTran", err)
	}
	if _, err := inner.SliceGet("SELECT 1"); !errors.Is(err, sqlmer.ErrTran) {
		t.Errorf("SliceGet() after inner commit = %v, want ErrTran", err)
	}
	if _, err := inner.CreateTransaction(); !errors.Is(err, sqlmer.ErrTran) {
		t.Errorf("CreateTransaction() after inner commit = %v, want ErrTran", err)
	}
	if err := outer.Commit(); err != nil {
		t.Fatal(err)
	}
}

func TestOuterCloseRollsBackActiveChildren(t *testing.T) {
	db := newSqliteDbClientForAbstractDbTest(t)
	outer, err := db.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer outer.Close()
	inner, err := outer.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer inner.Close()
	if err := inner.SizedExecute(1, "DELETE FROM go_TypeTest WHERE id=1"); err != nil {
		t.Fatal(err)
	}

	if err := outer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := inner.Commit(); !errors.Is(err, sqlmer.ErrTran) {
		t.Errorf("inner.Commit() after outer close = %v, want ErrTran", err)
	}
	if err := inner.Close(); err != nil {
		t.Fatal(err)
	}
	if ok, err := db.Exists("SELECT 1 FROM go_TypeTest WHERE id=1"); err != nil || !ok {
		t.Fatalf("row disappeared after outer close: ok=%v err=%v", ok, err)
	}
}

func TestNestedRollbackInvalidatesPendingRows(t *testing.T) {
	db := newSqliteDbClientForAbstractDbTest(t)
	outer, err := db.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer outer.Close()
	inner, err := outer.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer inner.Close()

	// SQLite 可能到第一次 Next 才真正执行写入，不能让游标跨越保存点。
	row, err := inner.Row("DELETE FROM go_TypeTest WHERE id=1 RETURNING id")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := inner.Rows("DELETE FROM go_TypeTest WHERE id=2 RETURNING id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	if err := inner.Rollback(); err != nil {
		t.Fatal(err)
	}
	if got, err := row.MapScan(); err == nil {
		t.Errorf("row after rollback = %v, want error", got)
	}
	if rows.Next() {
		t.Error("rows.Next() succeeded after rollback")
	}
	if err := rows.Close(); err != nil {
		t.Fatal(err)
	}
	if err := outer.Commit(); err != nil {
		t.Fatal(err)
	}
	if n, _, err := db.Scalar("SELECT COUNT(*) FROM go_TypeTest WHERE id IN (1,2)"); err != nil || n != int64(2) {
		t.Fatalf("row count after rollback = %v, %v, want 2", n, err)
	}
}

func TestRollbackKeepsSavepointsSeparateFromCaller(t *testing.T) {
	db := newSqliteDbClientForAbstractDbTest(t)
	outer, err := db.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer outer.Close()
	inner, err := outer.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer inner.Close()
	for _, query := range []string{
		"DELETE FROM go_TypeTest WHERE id=1",
		"SAVEPOINT sqlmer_1",
		"DELETE FROM go_TypeTest WHERE id=2",
	} {
		if _, err := inner.Execute(query); err != nil {
			t.Fatal(err)
		}
	}
	if err := inner.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := outer.Commit(); err != nil {
		t.Fatal(err)
	}
	if n, _, err := db.Scalar("SELECT COUNT(*) FROM go_TypeTest WHERE id IN (1,2)"); err != nil || n != int64(2) {
		t.Fatalf("after inner rollback row count = %v, %v, want 2", n, err)
	}
}
