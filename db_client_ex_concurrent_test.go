package sqlmer_test

import (
	"sync"
	"testing"

	"github.com/bunnier/sqlmer"
	"github.com/bunnier/sqlmer/sqlite"
)

func TestConcurrentStructMapping(t *testing.T) {
	db, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Db.Close()
	db.Db.SetMaxOpenConns(8)
	if err := db.Db.Ping(); err != nil {
		t.Fatal(err)
	}

	type user struct{ UserId int64 }
	const query = "SELECT 5 AS user_id"
	clients := []*sqlmer.DbClientEx{sqlmer.Extend(db), sqlmer.Extend(db)}
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range 32 {
		c := clients[i%len(clients)]
		wg.Go(func() {
			<-start
			if i%4 < 2 {
				var u user
				if ok, err := c.GetStruct(&u, query); err != nil || !ok || u.UserId != 5 {
					t.Errorf("GetStruct() = %#v, %t, %v", u, ok, err)
				}
				return
			}
			got, err := c.ListOf(user{}, query)
			if rows, ok := got.([]user); err != nil || !ok || len(rows) != 1 || rows[0].UserId != 5 {
				t.Errorf("ListOf() = %#v, %v", got, err)
			}
		})
	}
	close(start)
	wg.Wait()
}
