package mssql

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/bunnier/sqlmer"
)

func Test_bindMsSqlArgs(t *testing.T) {
	t.Run("map", func(t *testing.T) {
		oriSql := "SELECT * FROM go_TypeTest WHERE Id=@id"
		args := []any{
			map[string]any{
				"id": 1,
			},
		}
		wantSql := "SELECT * FROM go_TypeTest WHERE Id=@id"
		wantParam := []any{sql.Named("id", 1)}

		fixedSql, gotArgs, err := bindArgs(oriSql, args...)
		if err != nil {
			t.Error(err)
			return
		}

		if fixedSql != wantSql {
			t.Errorf("bindArgs() sql = %v, wantSql %v", fixedSql, wantSql)
		}

		if !reflect.DeepEqual(gotArgs, wantParam) {
			t.Errorf("bindArgs() args = %v, wantParam %v", gotArgs, wantParam)
		}
	})

	t.Run("index", func(t *testing.T) {
		oriSql := "SELECT * FROM go_TypeTest WHERE Id=@p1 OR Id=@p2"
		args := []any{1, 2}
		wantSql := "SELECT * FROM go_TypeTest WHERE Id=@p1 OR Id=@p2"
		wantParam := []any{1, 2}

		fixedSql, gotArgs, err := bindArgs(oriSql, args...)
		if err != nil {
			t.Error(err)
			return
		}

		if fixedSql != wantSql {
			t.Errorf("bindArgs() sql = %v, wantSql %v", fixedSql, wantSql)
		}

		if !reflect.DeepEqual(gotArgs, wantParam) {
			t.Errorf("bindArgs() args = %v, wantParam %v", gotArgs, wantParam)
		}
	})
}

func TestBindMsSqlArgsUTF8BeforeTrailingParameter(t *testing.T) {
	const query = "SELECT N'中文', @price"
	got, args, err := bindArgs(query, map[string]any{"price": 42})
	if err != nil {
		t.Fatal(err)
	}
	if got != query || !reflect.DeepEqual(args, []any{sql.Named("price", 42)}) {
		t.Fatalf("bindArgs() = %q, %#v", got, args)
	}
}

func TestBindMsSqlArgsComments(t *testing.T) {
	const prefix = "SELECT [--], '/*' FROM #tmp /* outer /* inner */ @x */ -- don't bind @y\r\nWHERE id IN ("
	got, args, err := bindArgs(prefix+"@ids)/* @unused */", map[string]any{"ids": []int{1, 2}})
	want := []any{sql.Named("ids_0", 1), sql.Named("ids_1", 2)}
	if err != nil || got != prefix+"@ids_0,@ids_1)/* @unused */" || !reflect.DeepEqual(args, want) {
		t.Fatalf("bindArgs() = %q, %#v, %v", got, args, err)
	}
}

func TestBindMsSqlNilArgument(t *testing.T) {
	query, args, err := bindArgs("SELECT @p1", nil)
	if err != nil || query != "SELECT @p1" || !reflect.DeepEqual(args, []any{nil}) {
		t.Fatalf("got %q %#v %v", query, args, err)
	}
}

func TestBindMsSqlEmptySlice(t *testing.T) {
	if _, _, err := bindArgs("UPDATE t SET n=@p1", []int{}); !errors.Is(err, sqlmer.ErrParseParamFailed) {
		t.Fatalf("expected parameter error, got %v", err)
	}
	sqlText, args, err := bindArgs("SELECT 1 WHERE id IN (/* ids */ @ids)", map[string]any{"ids": []int{}})
	if err != nil || sqlText != "SELECT 1 WHERE id IN (/* ids */ NULL)" || len(args) != 0 {
		t.Fatalf("%q %#v %v", sqlText, args, err)
	}
}

func TestBindMsSqlMissingNamedArgument(t *testing.T) {
	query := "UPDATE t SET n=@note WHERE id=@id"
	if _, _, err := bindArgs(query, map[string]any{"id": 1}); !errors.Is(err, sqlmer.ErrParseParamFailed) {
		t.Fatalf("missing key: %v", err)
	}
	got, args, err := bindArgs(query, map[string]any{"id": 1, "note": nil})
	if err != nil || got != query || !reflect.DeepEqual(args, []any{sql.Named("note", nil), sql.Named("id", 1)}) {
		t.Fatalf("explicit NULL: %q %#v %v", got, args, err)
	}
}
