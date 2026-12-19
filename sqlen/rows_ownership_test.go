package sqlen_test

import (
	"database/sql"
	"reflect"
	"testing"

	"github.com/bunnier/sqlmer/sqlen"
)

// 自定义 Scanner 可在下一次调用时重用自己的底层内存，不能跨行共享实例。
type scratchScanner struct{ buf []byte }

func (s *scratchScanner) Scan(src any) error {
	s.buf = append(s.buf[:0], src.([]byte)...)
	return nil
}

func TestSliceScanRowsOwnTheirData(t *testing.T) {
	_, db := newSqliteEnhanceForTest(t)
	cols := map[string]reflect.Type{
		"dynamic": reflect.TypeFor[any](),
		"binary":  reflect.TypeFor[[]byte](),
		"raw":     reflect.TypeFor[sql.RawBytes](),
		"custom":  reflect.TypeFor[scratchScanner](),
	}
	enhanced := sqlen.NewDbEnhance(db, func(c *sql.ColumnType) reflect.Type {
		return cols[c.Name()]
	}, func(*sql.ColumnType, *any) {})
	rows, err := enhanced.EnhancedQuery(`SELECT x'41' AS dynamic, x'42' AS binary, x'43' AS raw, x'44' AS custom
		UNION ALL SELECT x'61', x'62', x'63', x'64'
		UNION ALL SELECT NULL, x'', NULL, x'65'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	var got [][]any
	for rows.Next() {
		row, err := rows.SliceScan()
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, row)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	want := [][]any{
		{[]byte("A"), []byte("B"), sql.RawBytes("C"), scratchScanner{[]byte("D")}},
		{[]byte("a"), []byte("b"), sql.RawBytes("c"), scratchScanner{[]byte("d")}},
		{nil, []byte{}, nil, scratchScanner{[]byte("e")}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("scanned rows after EOF = %#v, want %#v", got, want)
	}
}
