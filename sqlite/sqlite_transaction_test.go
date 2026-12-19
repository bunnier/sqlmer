package sqlite_test

import (
	"testing"

	"github.com/bunnier/sqlmer/internal/testenv"
)

func Test_SqliteTransaction(t *testing.T) {
	db, err := testenv.NewSqliteClient()
	if err != nil {
		t.Fatal(err)
	}
	testenv.CheckTransactions(t, db, `INSERT INTO go_TypeTest
		(intTest, tinyintTest, smallIntTest, bigIntTest, unsignedTest, varcharTest, charTest, charTextTest,
		dateTest, dateTimeTest, timestampTest, floatTest, doubleTest, decimalTest, bitTest)
		VALUES
		(31, 31, 31, 31, 31, '行31', '行31char', '行31text', '2021-07-31', '2021-07-31 15:38:50.425', '2021-07-31 15:38:50.425', 31.456, 31.15678, '31.45678999', 0),
		(30, 30, 30, 30, 30, '行30', '行30char', '行30text', '2021-07-30', '2021-07-30 15:38:50.425', '2021-07-30 15:38:50.425', 30.456, 30.15678, '30.45678999', 0)`)
}
