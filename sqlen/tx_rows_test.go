package sqlen

import (
	"database/sql"
	"testing"

	_ "github.com/ncruces/go-sqlite3/driver"
	_ "github.com/ncruces/go-sqlite3/embed"
)

func TestTransactionReleasesExhaustedRows(t *testing.T) {
	db, err := sql.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	raw, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer raw.Rollback()
	tx := NewTxEnhance(raw, NewDbEnhance(db, nil, nil))
	for _, query := range []string{"SELECT 1", "SELECT 1 WHERE 0"} {
		rows, err := tx.EnhancedQuery(query)
		if err != nil {
			t.Fatal(err)
		}
		if len(tx.openRows) != 1 {
			t.Fatal("active rows not tracked")
		}
		for rows.Next() {
			var value int
			if err := rows.Scan(&value); err != nil {
				t.Fatal(err)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		if n := len(tx.openRows); n != 0 {
			t.Fatalf("after %q reached EOF, retained %d cursors", query, n)
		}
	}
}
