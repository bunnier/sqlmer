//go:build go1.27

package sqlmer_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/bunnier/sqlmer"
	"github.com/bunnier/sqlmer/sqlite"
	"github.com/bunnier/sqlmer/wrap"
)

func TestGenericMethodsAlongsideDbClient(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()
	c := sqlmer.Extend(db)
	var legacy sqlmer.DbClient = c
	type user struct{ UserId int64 }
	const query = "SELECT @p1 AS user_id"
	raw, err := legacy.Get(query, 7)
	if err != nil || raw["user_id"] != int64(7) {
		t.Fatalf("Get = %#v, %v", raw, err)
	}
	got, hit, err := c.GetAs[user](query, 7)
	if err != nil || !hit || got != (user{7}) {
		t.Fatalf("GetAs = %#v, %v, %v", got, hit, err)
	}
	old, err := c.ListOf(user{}, query, 7)
	if err != nil {
		t.Fatal(err)
	}
	if list := c.MustListAs[user](query, 7); !reflect.DeepEqual(list, old) {
		t.Fatalf("MustListAs = %#v, ListOf = %#v", list, old)
	}
}

func TestGenericMethodsOnWrappedNestedTransactions(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()
	db.Db.SetMaxOpenConns(1)
	if _, err := db.Execute("CREATE TABLE events (id INTEGER PRIMARY KEY, at DATETIME)"); err != nil {
		t.Fatal(err)
	}

	var calls []string
	c := sqlmer.Extend(wrap.Extend(db, func(q string, args []any) func(error) {
		return func(err error) { calls = append(calls, q) }
	}))
	c.Conv.Conf.TimeToString = func(tm time.Time) (string, error) {
		return tm.Format("2006/01/02"), nil
	}

	const insert = "INSERT INTO events VALUES (@p1, '2026-01-02 03:04:05')"
	const one = "SELECT at FROM events WHERE id=@id"
	const all = "SELECT id FROM events ORDER BY id"
	outer := c.MustCreateTransactionEx()
	defer outer.Close()
	outer.MustExecute(insert, 1)
	inner := outer.MustCreateTransactionEx()
	defer inner.Close()
	inner.MustExecute(insert, 2)

	v, hit, err := inner.ScalarAs[string](one, map[string]any{"id": 2})
	if err != nil || !hit || v == nil || *v != "2026/01/02" {
		t.Fatalf("ScalarAs did not use the nested transaction and inherited conversion: %v, %v, %v", v, hit, err)
	}
	inner.MustRollback()
	if ids := outer.MustListAs[int64](all); !reflect.DeepEqual(ids, []int64{1}) {
		t.Fatalf("outer transaction after rollback = %v", ids)
	}
	outer.MustCommit()
	type event struct{ At string }
	got, hit := c.MustGetAs[event](one, map[string]any{"id": 1})
	if !hit || got.At != "2026/01/02" {
		t.Fatalf("committed event = %#v, %v", got, hit)
	}
	if want := []string{insert, insert, one, all, one}; !reflect.DeepEqual(calls, want) {
		t.Fatalf("wrapped queries = %q, want %q", calls, want)
	}
}
