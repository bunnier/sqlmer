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
