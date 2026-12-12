package testenv

import (
	"testing"

	"github.com/bunnier/sqlmer"
)

// CheckNestedTransactions 在各驱动的事务测试中使用 TinyIntTest=31 的临时记录。
// 依次写入外层值和内层值，等两个 defer 都执行后，再从事务外核对最终数据。
func CheckNestedTransactions(t *testing.T, db sqlmer.DbClient) {
	t.Helper()
	const update = "UPDATE go_TypeTest SET IntTest=@p1 WHERE TinyIntTest=31"
	rollbackAndClose := func(tx sqlmer.TransactionKeeper) error {
		if err := tx.Rollback(); err != nil {
			return err
		}
		return tx.Close()
	}
	for _, tc := range []struct {
		name         string
		inner, outer func(sqlmer.TransactionKeeper) error
		want         int64
	}{
		{"bothCommit", sqlmer.TransactionKeeper.Commit, sqlmer.TransactionKeeper.Commit, 33},
		{"innerRollback", rollbackAndClose, sqlmer.TransactionKeeper.Commit, 32},
		{"innerClose", sqlmer.TransactionKeeper.Close, sqlmer.TransactionKeeper.Commit, 32},
		{"outerRollback", sqlmer.TransactionKeeper.Commit, sqlmer.TransactionKeeper.Rollback, 31},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Cleanup(func() {
				if _, err := db.Execute(update, 31); err != nil {
					t.Error(err)
				}
			})
			func() {
				outer, err := db.CreateTransaction()
				if err != nil {
					t.Fatal(err)
				}
				defer outer.Close()
				if err := outer.SizedExecute(1, update, 32); err != nil {
					t.Fatal(err)
				}
				inner, err := outer.CreateTransaction()
				if err != nil {
					t.Fatal(err)
				}
				defer inner.Close()
				if err := inner.SizedExecute(1, update, 33); err != nil {
					t.Fatal(err)
				}
				if err := tc.inner(inner); err != nil {
					t.Fatal(err)
				}
				if err := tc.outer(outer); err != nil {
					t.Fatal(err)
				}
			}()

			got, hit, err := db.Scalar("SELECT IntTest FROM go_TypeTest WHERE TinyIntTest=31")
			if err != nil || !hit || got != tc.want {
				t.Fatalf("IntTest = (%v, %v, %v), want (%d, true, nil)", got, hit, err, tc.want)
			}
		})
	}
}
