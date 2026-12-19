package sqlmer_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/bunnier/sqlmer"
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

func TestExecuteSQLiteParameterDoesNotShiftBindings(t *testing.T) {
	db := newSqliteDbClientForAbstractDbTest(t)
	for _, name := range []string{"备注", "note备注", "备注_1", "$备注", "::x", "名$称", "name::suffix"} {
		t.Run(name, func(t *testing.T) {
			// 如果只绑定 @id，SQLite 会把它赋给第一个占位符，导致 WHERE 匹配所有行。
			query := "UPDATE go_TypeTest SET varcharTest=@" + name + " WHERE id=coalesce(@id,id)"
			if err := db.SizedExecute(1, query, map[string]any{name: name, "id": 1}); err != nil {
				t.Fatal(err)
			}
			rows, err := db.SliceGet("SELECT varcharTest FROM go_TypeTest WHERE id IN (1,2) ORDER BY id")
			want := []map[string]any{{"varcharTest": name}, {"varcharTest": "行2"}}
			if err != nil || !reflect.DeepEqual(rows, want) {
				t.Fatalf("rows = %#v, err = %v, want %#v", rows, err, want)
			}
		})
	}
}

func TestNilParameter(t *testing.T) {
	db := newSqliteDbClientForAbstractDbTest(t)
	for _, args := range [][]any{
		{nil},
		{map[string]any{"k": 1}, nil},
		{nil, map[string]any{"k": 1}},
		{map[string]any{}, (*int)(nil)},
	} {
		v, ok, err := db.Scalar("SELECT @p1", args...)
		if err != nil || !ok || v != nil {
			t.Errorf("Scalar(%#v) = (%v, %t, %v), want (nil, true, nil)", args, v, ok, err)
		}
	}
}

func TestEmptySliceCannotClearScalar(t *testing.T) {
	db := newSqliteDbClientForAbstractDbTest(t)
	_, err := db.Execute("UPDATE go_TypeTest SET nullTextTest=@n WHERE id=3", map[string]any{"n": []string{}})
	if !errors.Is(err, sqlmer.ErrParseParamFailed) {
		t.Fatalf("expected parameter error, got %v", err)
	}
	v, ok, err := db.Scalar("SELECT nullTextTest FROM go_TypeTest WHERE id=3")
	if err != nil || !ok || v != "行3text" {
		t.Fatalf("unexpected stored value %v, %v, %v", v, ok, err)
	}
}
