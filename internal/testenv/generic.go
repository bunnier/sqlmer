//go:build go1.27

package testenv

import (
	"slices"
	"testing"

	"github.com/bunnier/sqlmer"
)

// CheckGenericQueries 验证不同驱动的参数绑定、类型映射和事务查询。
func CheckGenericQueries(t *testing.T, db sqlmer.DbClient) {
	t.Helper()
	c := sqlmer.Extend(db)
	type row struct{ UserId int64 }
	first, hit, err := c.GetAs[row]("SELECT id AS user_id FROM go_TypeTest WHERE id=@id", map[string]any{"id": 1})
	if err != nil || !hit || first.UserId != 1 {
		t.Fatalf("GetAs = %#v, %v, %v", first, hit, err)
	}
	tx, err := c.CreateTransactionEx()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Close()
	got, err := tx.ListAsContext[row](t.Context(), "SELECT id AS user_id FROM go_TypeTest WHERE id IN (@p1) ORDER BY id", []int{1, 2})
	if err != nil || !slices.Equal(got, []row{{1}, {2}}) {
		t.Fatalf("ListAsContext = %#v, %v", got, err)
	}
	count, hit, err := tx.ScalarAs[int]("SELECT COUNT(*) FROM go_TypeTest WHERE id IN (@p1)", []int{1, 2})
	if err != nil || !hit || count == nil || *count != len(got) {
		t.Fatalf("ScalarAs = %v, %v, %v", count, hit, err)
	}
}
