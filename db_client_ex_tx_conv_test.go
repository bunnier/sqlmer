package sqlmer_test

import (
	"testing"
	"time"

	"github.com/bunnier/sqlmer"
)

func TestTransactionInheritsConversion(t *testing.T) {
	c := getSqliteClientExForTest(t)
	c.Conv.Conf.TimeToString = func(tm time.Time) (string, error) {
		return tm.Format("2006-01-02"), nil
	}

	check := func(client *sqlmer.DbClientEx) {
		t.Helper()
		got, ok, err := client.ScalarString("SELECT timestampTest FROM go_TypeTest WHERE id=1")
		if err != nil || !ok || got == nil {
			t.Fatalf("ScalarString returned %v, %v, %v", got, ok, err)
		}
		if *got != "2021-07-01" {
			t.Errorf("got %q, want configured date format", *got)
		}
	}
	check(c)

	tx, err := c.CreateTransactionEx()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Close()
	check(tx.DbClientEx)

	child := tx.MustCreateTransaction()
	defer child.Close()
	check(child.DbClientEx)
}
