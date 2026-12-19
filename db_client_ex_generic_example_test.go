//go:build go1.27

package sqlmer_test

import (
	"fmt"

	"github.com/bunnier/sqlmer"
	"github.com/bunnier/sqlmer/sqlite"
)

func ExampleDbClientEx_GetAs() {
	raw, err := sqlite.NewSqliteDbClient(":memory:")
	if err != nil {
		panic(err)
	}
	defer raw.Db.Close()
	db := sqlmer.Extend(raw)
	db.MustExecute("CREATE TABLE users(id INTEGER PRIMARY KEY, name TEXT, score INTEGER)")
	db.MustExecute("INSERT INTO users VALUES(1, 'Alice', NULL), (2, 'Bob', 0)")

	type User struct {
		Id   int
		Name string
	}
	user, hit, err := db.GetAs[User]("SELECT id, name FROM users WHERE id=@p1", 1)
	if err != nil {
		panic(err)
	}
	fmt.Println(user.Name, hit)
	users := db.MustListAs[User]("SELECT id, name FROM users ORDER BY id")
	fmt.Println(users)
	score, hit := db.MustScalarAs[int]("SELECT score FROM users WHERE id=@p1", 1)
	fmt.Println(score == nil, hit)
	// Output:
	// Alice true
	// [{1 Alice} {2 Bob}]
	// true true
}
