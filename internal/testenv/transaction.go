package testenv

import (
	"errors"
	"testing"

	"github.com/bunnier/sqlmer"
)

// MysqlTransactionRows 供 MySQL 和 wrap 两个测试包复用。
const MysqlTransactionRows = `INSERT INTO go_TypeTest
	(intTest, tinyintTest, smallIntTest, bigIntTest, unsignedTest, varcharTest, charTest, charTextTest,
	dateTest, dateTimeTest, timestampTest, floatTest, doubleTest, decimalTest, bitTest)
	VALUES
	(31, 31, 31, 31, 31, N'行31', '行31char', '行31text', '2021-07-31', '2021-07-31 15:38:50.425', '2021-07-31 15:38:50.425', 31.456, 31.15678, 31.45678999, 0),
	(30, 30, 30, 30, 30, N'行30', '行30char', '行30text', '2021-07-30', '2021-07-30 15:38:50.425', '2021-07-30 15:38:50.425', 30.456, 30.15678, 30.45678999, 0)`

// CheckTransactions 在各驱动和 wrap 上运行相同的事务检查。
// insert 必须用一条语句插入 TinyIntTest 为 30 和 31 的两条测试记录。
func CheckTransactions(t *testing.T, db sqlmer.DbClient, insert string) {
	t.Helper()
	if _, err := db.Execute(insert); err != nil {
		t.Fatalf("prepare transaction rows: %v", err)
	}
	t.Cleanup(func() {
		if _, err := db.Execute("DELETE FROM go_TypeTest WHERE TinyIntTest IN (30, 31)"); err != nil {
			t.Errorf("clean transaction rows: %v", err)
		}
	})

	CheckNestedTransactions(t, db)

	commit, rollback := sqlmer.TransactionKeeper.Commit, sqlmer.TransactionKeeper.Rollback
	for _, tc := range []struct {
		name          string
		id            int
		finish, retry func(sqlmer.TransactionKeeper) error
		wantExists    bool
	}{
		{"rollback", 30, rollback, nil, true},
		{"commit", 30, commit, nil, false},
		{"commitAfterRollback", 31, rollback, commit, true},
		{"rollbackAfterCommit", 31, commit, rollback, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := db.CreateTransaction()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Close()

			n, err := tx.Execute("DELETE FROM go_TypeTest WHERE TinyIntTest=@p1", tc.id)
			if err != nil || n != 1 {
				t.Fatalf("Execute() = (%d, %v), want (1, nil)", n, err)
			}
			if err := tc.finish(tx); err != nil {
				t.Fatal(err)
			}
			if tc.retry != nil {
				if err := tc.retry(tx); !errors.Is(err, sqlmer.ErrTran) {
					t.Errorf("second transaction operation = %v, want ErrTran", err)
				}
			}
			exists, err := db.Exists("SELECT 1 FROM go_TypeTest WHERE TinyIntTest=@p1", tc.id)
			if err != nil || exists != tc.wantExists {
				t.Fatalf("Exists() = (%t, %v), want (%t, nil)", exists, err, tc.wantExists)
			}
		})
	}

	for _, tc := range []struct {
		name   string
		finish func(sqlmer.TransactionKeeper) error
	}{
		{"embeddedCommit", commit},
		{"embeddedRollback", rollback},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx, err := db.CreateTransaction()
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Close()
			checkEmbeddedTransaction(t, tx, 4, tc.finish)
			if err := tx.Commit(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func checkEmbeddedTransaction(t *testing.T, parent sqlmer.TransactionKeeper, depth int, finish func(sqlmer.TransactionKeeper) error) {
	t.Helper()
	tx, err := parent.CreateTransaction()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Close()
	if depth > 1 {
		checkEmbeddedTransaction(t, tx, depth-1, finish)
	}
	if err := finish(tx); err != nil {
		t.Fatal(err)
	}
}
