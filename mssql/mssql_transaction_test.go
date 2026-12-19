package mssql_test

import (
	"testing"

	"github.com/bunnier/sqlmer/internal/testenv"
)

func Test_MssqlTransaction(t *testing.T) {
	db := getMsSqlClientOrSkip(t)
	testenv.CheckTransactions(t, db, `INSERT INTO go_TypeTest
		(TinyIntTest, SmallIntTest, IntTest, BitTest, NvarcharTest, VarcharTest, NcharTest, CharTest,
		DateTimeTest, DateTime2Test, DateTest, TimeTest, MoneyTest, FloatTest, DecimalTest, BinaryTest)
		VALUES
		(30, 30, 30, 30, N'行30', 'Row30', N'行30', 'Row30', '2021-07-30 15:38:39.583', '2021-07-30 15:38:50.4257813', '2021-07-30', '12:30:01.345', 30.123, 30.12345, 30.45678999, 1),
		(31, 31, 31, 31, N'行31', 'Row31', N'行31', 'Row31', '2021-07-31 15:38:39.583', '2021-07-31 15:38:50.4257813', '2021-07-31', '12:31:01.345', 31.123, 31.12345, 31.45678999, 1)`)
}
