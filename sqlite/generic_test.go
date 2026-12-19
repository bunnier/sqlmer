//go:build go1.27

package sqlite_test

import (
	"testing"

	"github.com/bunnier/sqlmer/internal/testenv"
	"github.com/bunnier/sqlmer/sqlite"
)

func TestGenericQueries(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(testenv.TestConf.Sqlite)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()
	testenv.CheckGenericQueries(t, db)
}
