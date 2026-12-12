package sqlmer_test

import (
	"reflect"
	"testing"
)

func TestExecuteUTF8BeforeTrailingParameter(t *testing.T) {
	db := newSqliteDbClientForAbstractDbTest(t)
	err := db.SizedExecute(1, "UPDATE go_TypeTest SET varcharTest='中' WHERE id=@id_1",
		map[string]any{"id": 1, "id_1": 2})
	if err != nil {
		t.Fatal(err)
	}

	// 绑定到错误的 id 也会影响一行，必须核对实际修改的记录。
	rows, err := db.SliceGet("SELECT varcharTest FROM go_TypeTest WHERE id IN (1,2) ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	want := []map[string]any{{"varcharTest": "行1"}, {"varcharTest": "中"}}
	if !reflect.DeepEqual(rows, want) {
		t.Fatalf("rows = %#v, want %#v", rows, want)
	}
}

func TestExecuteCommentDoesNotHideParameter(t *testing.T) {
	db := newSqliteDbClientForAbstractDbTest(t)
	err := db.SizedExecute(1, "-- don't overwrite other records\nUPDATE go_TypeTest SET nullTextTest=@note WHERE id=2",
		map[string]any{"note": "fixed"})
	if err != nil {
		t.Fatal(err)
	}
	value, hit, err := db.Scalar("SELECT nullTextTest FROM go_TypeTest WHERE id=2")
	if err != nil || !hit || value != "fixed" {
		t.Fatalf("Scalar() = (%#v, %v, %v), want (fixed, true, nil)", value, hit, err)
	}
}
