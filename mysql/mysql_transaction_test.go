package mysql_test

import (
	"testing"

	"github.com/bunnier/sqlmer/internal/testenv"
)

func Test_MysqlTransaction(t *testing.T) {
	db, err := testenv.NewMysqlClient()
	if err != nil {
		t.Fatal(err)
	}
	testenv.CheckTransactions(t, db, testenv.MysqlTransactionRows)
}
