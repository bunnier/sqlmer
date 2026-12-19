package named2qm

import (
	"errors"
	"reflect"
	"testing"

	"github.com/bunnier/sqlmer"
)

// BindQuestionMarkArgs 为 MySQL、SQLite 共用实现，集成测试集中在本文件；驱动包不再重复测试。

func Test_BindQuestionMarkArgs_basic_map_binding(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id=@id"
	args := []any{
		map[string]any{
			"id": 1,
		},
	}
	wantSql := "SELECT * FROM go_TypeTest WHERE id=?"
	wantParam := []any{1}

	fixedSql, gotArgs, err := BindQuestionMarkArgs(oriSql, args...)
	if err != nil {
		t.Fatal(err)
	}
	if fixedSql != wantSql {
		t.Errorf("got sql = %v, want %v", fixedSql, wantSql)
	}
	if !reflect.DeepEqual(gotArgs, wantParam) {
		t.Errorf("got args = %v, want %v", gotArgs, wantParam)
	}
}

func Test_BindQuestionMarkArgs_map_binding_with_underscore(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE idv2=@id_id"
	args := []any{
		map[string]any{
			"id_id": 1,
		},
	}
	wantSql := "SELECT * FROM go_TypeTest WHERE idv2=?"
	wantParam := []any{1}

	fixedSql, gotArgs, err := BindQuestionMarkArgs(oriSql, args...)
	if err != nil {
		t.Fatal(err)
	}
	if fixedSql != wantSql {
		t.Errorf("got sql = %v, want %v", fixedSql, wantSql)
	}
	if !reflect.DeepEqual(gotArgs, wantParam) {
		t.Errorf("got args = %v, want %v", gotArgs, wantParam)
	}
}

func Test_BindQuestionMarkArgs_map_binding_multiple_params(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE idv2=@id_id AND id=@id"
	args := []any{
		map[string]any{
			"id_id": 1,
			"id":    2,
		},
	}
	wantSql := "SELECT * FROM go_TypeTest WHERE idv2=? AND id=?"
	wantParam := []any{1, 2}

	fixedSql, gotArgs, err := BindQuestionMarkArgs(oriSql, args...)
	if err != nil {
		t.Fatal(err)
	}
	if fixedSql != wantSql {
		t.Errorf("got sql = %v, want %v", fixedSql, wantSql)
	}
	if !reflect.DeepEqual(gotArgs, wantParam) {
		t.Errorf("got args = %v, want %v", gotArgs, wantParam)
	}
}

func Test_BindQuestionMarkArgs_map_binding_missing_param(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id=@id1 OR id=@id2"
	args := []any{
		map[string]any{
			"id": 1,
		},
	}

	_, _, err := BindQuestionMarkArgs(oriSql, args...)
	if !errors.Is(err, sqlmer.ErrParseParamFailed) {
		t.Errorf("error = %v, want %v", err, sqlmer.ErrParseParamFailed)
	}
}

func Test_BindQuestionMarkArgs_basic_index_binding(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id=@p1"
	args := []any{1}
	wantSql := "SELECT * FROM go_TypeTest WHERE id=?"
	wantParam := []any{1}

	fixedSql, gotArgs, err := BindQuestionMarkArgs(oriSql, args...)
	if err != nil {
		t.Fatal(err)
	}
	if fixedSql != wantSql {
		t.Errorf("got sql = %v, want %v", fixedSql, wantSql)
	}
	if !reflect.DeepEqual(gotArgs, wantParam) {
		t.Errorf("got args = %v, want %v", gotArgs, wantParam)
	}
}

func Test_BindQuestionMarkArgs_index_binding_insufficient_params(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id=@p1 AND id=@p2"
	args := []any{1}

	_, _, err := BindQuestionMarkArgs(oriSql, args...)
	if !errors.Is(err, sqlmer.ErrParseParamFailed) {
		t.Errorf("error = %v, want %v", err, sqlmer.ErrParseParamFailed)
	}
}

func Test_BindQuestionMarkArgs_index_binding_invalid_reference(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id=@p3"
	args := []any{1}

	_, _, err := BindQuestionMarkArgs(oriSql, args...)
	if !errors.Is(err, sqlmer.ErrParseParamFailed) {
		t.Errorf("error = %v, want %v", err, sqlmer.ErrParseParamFailed)
	}
}

func Test_BindQuestionMarkArgs_invalid_param_format(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id=@test"
	args := []any{1}

	_, _, err := BindQuestionMarkArgs(oriSql, args...)
	if !errors.Is(err, sqlmer.ErrParseParamFailed) {
		t.Errorf("error = %v, want %v", err, sqlmer.ErrParseParamFailed)
	}
}

func Test_BindQuestionMarkArgs_invalid_param_name(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id=@pttt"
	args := []any{1}

	_, _, err := BindQuestionMarkArgs(oriSql, args...)
	if !errors.Is(err, sqlmer.ErrParseParamFailed) {
		t.Errorf("error = %v, want %v", err, sqlmer.ErrParseParamFailed)
	}
}

func Test_BindQuestionMarkArgs_reuse_index_param(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id=@p1 AND id=@p1"
	args := []any{1}
	wantSql := "SELECT * FROM go_TypeTest WHERE id=? AND id=?"
	wantParam := []any{1, 1}

	fixedSql, gotArgs, err := BindQuestionMarkArgs(oriSql, args...)
	if err != nil {
		t.Fatal(err)
	}
	if fixedSql != wantSql {
		t.Errorf("got sql = %v, want %v", fixedSql, wantSql)
	}
	if !reflect.DeepEqual(gotArgs, wantParam) {
		t.Errorf("got args = %v, want %v", gotArgs, wantParam)
	}
}

func Test_BindQuestionMarkArgs_excess_params(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id=@p3 AND id=@p3"
	args := []any{1, 2, 3, 4, 5, 6, 7}
	wantSql := "SELECT * FROM go_TypeTest WHERE id=? AND id=?"
	wantParam := []any{3, 3}

	fixedSql, gotArgs, err := BindQuestionMarkArgs(oriSql, args...)
	if err != nil {
		t.Fatal(err)
	}
	if fixedSql != wantSql {
		t.Errorf("got sql = %v, want %v", fixedSql, wantSql)
	}
	if !reflect.DeepEqual(gotArgs, wantParam) {
		t.Errorf("got args = %v, want %v", gotArgs, wantParam)
	}
}

func Test_BindQuestionMarkArgs_array_binding_in_clause(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id IN (@ids)"
	args := []any{
		map[string]any{
			"ids": []int{1, 2, 3},
		},
	}
	wantSql := "SELECT * FROM go_TypeTest WHERE id IN (?,?,?)"
	wantParam := []any{1, 2, 3}

	fixedSql, gotArgs, err := BindQuestionMarkArgs(oriSql, args...)
	if err != nil {
		t.Fatal(err)
	}
	if fixedSql != wantSql {
		t.Errorf("got sql = %v, want %v", fixedSql, wantSql)
	}
	if !reflect.DeepEqual(gotArgs, wantParam) {
		t.Errorf("got args = %v, want %v", gotArgs, wantParam)
	}
}

func Test_BindQuestionMarkArgs_complex_binding_with_array(t *testing.T) {
	oriSql := "SELECT * FROM go_TypeTest WHERE id!=@noid AND id IN (@ids)"
	args := []any{
		map[string]any{
			"noid": 4,
			"ids":  []int{1, 2, 3},
		},
	}
	wantSql := "SELECT * FROM go_TypeTest WHERE id!=? AND id IN (?,?,?)"
	wantParam := []any{4, 1, 2, 3}

	fixedSql, gotArgs, err := BindQuestionMarkArgs(oriSql, args...)
	if err != nil {
		t.Fatal(err)
	}
	if fixedSql != wantSql {
		t.Errorf("got sql = %v, want %v", fixedSql, wantSql)
	}
	if !reflect.DeepEqual(gotArgs, wantParam) {
		t.Errorf("got args = %v, want %v", gotArgs, wantParam)
	}
}

func TestBindQuestionMarkArgsUTF8BeforeTrailingParameter(t *testing.T) {
	query, args, err := BindQuestionMarkArgs("SELECT '中文', @p1", 42)
	if err != nil {
		t.Fatal(err)
	}
	if query != "SELECT '中文', ?" || !reflect.DeepEqual(args, []any{42}) {
		t.Fatalf("BindQuestionMarkArgs() = %q, %#v", query, args)
	}
}

func TestBindQuestionMarkArgsComments(t *testing.T) {
	for _, tc := range []struct {
		sql, want string
	}{
		{"SELECT @p1/* @ignored */", "SELECT ?/* @ignored */"},
		{"SELECT 1 --@ignored ' ?\r\nWHERE 1 IN (@p1)", "SELECT 1 --@ignored ' ?\r\nWHERE 1 IN (?)"},
		{"SELECT 'it''s /*', \"--\", [@ignored], @p1 -- @x", "SELECT 'it''s /*', \"--\", [@ignored], ? -- @x"},
	} {
		got, args, err := BindQuestionMarkArgs(tc.sql, 42)
		if err != nil || got != tc.want || !reflect.DeepEqual(args, []any{42}) {
			t.Errorf("BindQuestionMarkArgs(%q) = %q, %#v, %v", tc.sql, got, args, err)
		}
	}
}

func TestBindQuestionMarkArgsCommentsBeforeSlice(t *testing.T) {
	got, args, err := BindQuestionMarkArgs("SELECT /* ? */ 1 WHERE 1 IN (@ids)", map[string]any{"ids": []int{1, 2}})
	if err != nil || got != "SELECT /* ? */ 1 WHERE 1 IN (?,?)" || !reflect.DeepEqual(args, []any{1, 2}) {
		t.Fatalf("BindQuestionMarkArgs() = %q, %#v, %v", got, args, err)
	}
}

func TestBindQuestionMarkArgsCommentAtSign(t *testing.T) {
	const query = "SELECT 1 /* @ */"
	got, args, err := BindQuestionMarkArgs(query)
	if err != nil || got != query || len(args) != 0 {
		t.Fatalf("BindQuestionMarkArgs() = %q, %#v, %v", got, args, err)
	}
}

func TestCommentDialectCache(t *testing.T) {
	const query = "SELECT @p1--2 + @p2"
	custom, err := NewMySQLBinder(1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		binder *QuestionMarkSqlBinder
		want   string
		args   []any
	}{
		{defaultQuestionMarkBinder, "SELECT ?--2 + @p2", []any{1}},
		{mysqlBinder, "SELECT ?--2 + ?", []any{1, 2}},
		{custom, "SELECT ?--2 + ?", []any{1, 2}},
	} {
		got, args, err := tc.binder.BindQuestionMarkArgs(query, 1, 2)
		if err != nil || got != tc.want || !reflect.DeepEqual(args, tc.args) {
			t.Errorf("BindQuestionMarkArgs() = %q, %#v, %v, want %q, %#v", got, args, err, tc.want, tc.args)
		}
	}
}

func FuzzBindUnicodeParameter(f *testing.F) {
	for _, name := range []string{"备注", "user编号", "id", "Δ_1", "a\u0301"} {
		f.Add(name)
	}
	f.Fuzz(func(t *testing.T, name string) {
		if name == "" || len(name) > 128 {
			t.Skip()
		}
		for _, r := range name {
			if r < 128 && !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_') {
				t.Skip()
			}
		}
		const prefix = "SELECT '@备注', /* @忽略 */ "
		sqlText, args, err := BindQuestionMarkArgs(prefix+"@"+name+",@key", map[string]any{name: 7, "key": 9})
		first := 7
		if name == "key" {
			first = 9
		}
		if err != nil || sqlText != prefix+"?,?" || !reflect.DeepEqual(args, []any{first, 9}) {
			t.Fatalf("name %q: got %q, %#v, %v", name, sqlText, args, err)
		}
	})
}

func TestBindEmptySliceOnlyInList(t *testing.T) {
	for _, bind := range []func(string, ...any) (string, []any, error){BindQuestionMarkArgs, BindMySQLArgs} {
		for _, q := range []string{"SELECT @p1", "UPDATE t SET n=@p1", "SELECT min(@p1)", "SELECT 1 /* IN ( */ + @p1"} {
			if _, _, err := bind(q, []int{}); !errors.Is(err, sqlmer.ErrParseParamFailed) {
				t.Errorf("%q: %v", q, err)
			}
		}
		got, args, err := bind("SELECT 1 WHERE 1 not in /*list*/ ( @p1 )", []int{})
		if err != nil || got != "SELECT 1 WHERE 1 not in /*list*/ ( NULL )" || len(args) != 0 {
			t.Errorf("got %q %#v %v", got, args, err)
		}
		got, args, err = bind("SELECT @p1", []byte{})
		if err != nil || got != "SELECT ?" || !reflect.DeepEqual(args, []any{[]byte{}}) {
			t.Errorf("byte slice: %q %#v %v", got, args, err)
		}
	}
}
