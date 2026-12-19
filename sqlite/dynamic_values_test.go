package sqlite_test

import (
	"reflect"
	"testing"

	"github.com/bunnier/sqlmer/sqlite"
)

func TestSQLiteMixedExpressionValues(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()

	got, err := db.SliceGet("SELECT 0.5 AS x UNION ALL SELECT 9007199254740993")
	if err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{{"x": 0.5}, {"x": int64(9007199254740993)}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SliceGet() = %#v, want %#v", got, want)
	}
}

func TestSQLiteDeclaredColumnAcceptsNull(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()
	db.Db.SetMaxOpenConns(1)
	if _, err = db.Execute("CREATE TABLE t(n INTEGER, s TEXT, b BLOB)"); err != nil {
		t.Fatal(err)
	}
	if _, err = db.Execute("INSERT INTO t VALUES (1,'',x''),(NULL,NULL,NULL),('other','ok',x'01')"); err != nil {
		t.Fatal(err)
	}
	got, err := db.SliceGet("SELECT n,s,b FROM t ORDER BY rowid")
	if err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{
		{"n": int64(1), "s": "", "b": []byte{}},
		{"n": nil, "s": nil, "b": nil},
		{"n": "other", "s": "ok", "b": []byte{1}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("SliceGet() = %#v, want %#v", got, want)
	}
}
