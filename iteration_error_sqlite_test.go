package sqlmer_test

import (
	"errors"
	"testing"

	"github.com/bunnier/sqlmer"
	"github.com/bunnier/sqlmer/sqlite"
	"github.com/ncruces/go-sqlite3"
)

func TestQueryIterationErrorContext(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()
	const overflow = "SELECT abs(@p1)"
	const min = int64(-1 << 63)
	for _, tc := range []struct {
		name  string
		query string
		run   func(string) error
	}{
		{"Exists", overflow, func(q string) error { _, err := db.Exists(q, min); return err }},
		{"SliceGet", "SELECT 1 UNION ALL " + overflow, func(q string) error { _, err := db.SliceGet(q, min); return err }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.run(tc.query)
			var context *sqlmer.SqlContextError
			if !errors.Is(err, sqlmer.ErrExecutingSql) || !errors.As(err, &context) || context.RawSQL != tc.query {
				t.Fatalf("missing SQL context: %v", err)
			}
			if !errors.Is(err, sqlite3.ERROR) {
				t.Fatalf("lost underlying error: %v", err)
			}
		})
	}
}
