package sqlmer_test

import (
	"reflect"
	"testing"

	"github.com/bunnier/sqlmer"
	"github.com/bunnier/sqlmer/sqlite"
	"github.com/cmstar/go-conv"
)

func TestListOfStructFields(t *testing.T) {
	c := getSqliteClientExForTest(t)
	type user struct {
		Id   int64
		Name *string `conv:"user_name"`
	}
	const query = "SELECT id, varcharTest AS user_name, intTest FROM go_TypeTest WHERE id IN (1, 2) ORDER BY id"
	list, err := c.ListOf(user{}, query)
	if err != nil {
		t.Fatal(err)
	}
	first, second := "行1", "行2"
	want := []user{{1, &first}, {2, &second}}
	if !reflect.DeepEqual(list, want) {
		t.Fatalf("unexpected rows: %#v", list)
	}

	pointers, err := c.ListOf(new(user), query)
	if err != nil || !reflect.DeepEqual(pointers, []*user{&want[0], &want[1]}) {
		t.Fatalf("pointer rows=%#v err=%v", pointers, err)
	}
	type Keys struct{ Id int64 }
	type embedded struct{ *Keys }
	nested, err := c.ListOf(embedded{}, query)
	if err != nil || !reflect.DeepEqual(nested, []embedded{{&Keys{1}}, {&Keys{2}}}) {
		t.Fatalf("embedded rows=%#v err=%v", nested, err)
	}
	if v, err := c.ListOf(user{}, "SELECT 'invalid' AS id"); err == nil || v != nil {
		t.Fatalf("invalid conversion returned %#v, %v", v, err)
	}
}

func BenchmarkListOfStruct(b *testing.B) {
	db, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Db.Close()
	db.Db.SetMaxOpenConns(1)
	c := sqlmer.Extend(db)
	c.MustExecute("CREATE TABLE items(id INTEGER PRIMARY KEY, name TEXT NOT NULL, score REAL NOT NULL)")
	c.MustExecute("WITH RECURSIVE ns(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM ns WHERE n<256) INSERT INTO items SELECT n, 'name-'||n, 0.5+n FROM ns")
	type item struct {
		Id    int64
		Name  string
		Score float64
	}
	b.ReportAllocs()
	for b.Loop() {
		rows, err := c.ListOf(item{}, "SELECT id, name, score FROM items ORDER BY id")
		if err != nil {
			b.Fatal(err)
		}
		if got := rows.([]item); len(got) != 256 || got[255] != (item{256, "name-256", 256.5}) {
			b.Fatal("unexpected rows")
		}
	}
}

func binaryRowClient(t *testing.T) *sqlmer.DbClientEx {
	t.Helper()
	c := getSqliteClientExForTest(t)
	c.Conv.Conf.CustomConverters = []conv.ConvertFunc{
		func(src any, typ reflect.Type) (any, error) {
			if row, ok := src.(map[string]any); ok && typ == reflect.TypeFor[[]byte]() {
				return row["payload"], nil
			}
			return nil, nil
		},
	}
	return c
}

func TestListOfCustomBinaryRow(t *testing.T) {
	c := binaryRowClient(t)
	got, err := c.ListOf([]byte{}, "SELECT x'41' AS prefix, x'42' AS payload")
	if err != nil || !reflect.DeepEqual(got, [][]byte{{0x42}}) {
		t.Fatalf("ListOf custom converter received the wrong input: %#v, %v", got, err)
	}
}
