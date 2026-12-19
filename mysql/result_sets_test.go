package mysql_test

import (
	"reflect"
	"testing"

	"github.com/bunnier/sqlmer/internal/testenv"
	"github.com/bunnier/sqlmer/mysql"
	driver "github.com/go-sql-driver/mysql"
)

func TestMySQLMapScanAfterNextResultSet(t *testing.T) {
	cfg, err := driver.ParseDSN(testenv.TestConf.Mysql)
	if err != nil {
		t.Fatal(err)
	}
	cfg.MultiStatements = true
	db, err := mysql.NewMySqlDbClient(cfg.FormatDSN())
	if err != nil {
		testenv.SkipUnavailableDB(t, err)
	}
	defer db.Db.Close()

	rows, err := db.Rows("SELECT 1 AS first_id; SELECT 2 AS second_id; SELECT 'ok' AS label, 3 AS third_id")
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for i, want := range []map[string]any{
		{"first_id": int64(1)},
		{"second_id": int64(2)},
		{"label": "ok", "third_id": int64(3)},
	} {
		if i > 0 && !rows.NextResultSet() {
			t.Fatalf("missing result set %d: %v", i, rows.Err())
		}
		if !rows.Next() {
			t.Fatalf("empty result set %d: %v", i, rows.Err())
		}
		got, err := rows.MapScan()
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("result set %d = %#v, %v, want %#v", i, got, err, want)
		}
		if rows.Next() || rows.Err() != nil {
			t.Fatalf("unexpected row or error in result set %d: %v", i, rows.Err())
		}
	}
}
