package mysql_test

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/bunnier/sqlmer/internal/testenv"
	"github.com/bunnier/sqlmer/mysql"
	driver "github.com/go-sql-driver/mysql"
)

func TestMySQLTime(t *testing.T) {
	for _, parseTime := range []bool{false, true} {
		t.Run(fmt.Sprintf("parseTime=%t", parseTime), func(t *testing.T) {
			cfg, err := driver.ParseDSN(testenv.TestConf.Mysql)
			if err != nil {
				t.Fatal(err)
			}
			cfg.ParseTime = parseTime
			db, err := mysql.NewMySqlDbClient(cfg.FormatDSN())
			if err != nil {
				testenv.SkipUnavailableDB(t, err)
			}
			defer db.Db.Close()
			got, err := db.Get(`SELECT CAST('12:34:56' AS TIME) AS clock_time,
				CAST('-25:00:00.123456' AS TIME(6)) AS negative_time,
				CAST('123:45:00' AS TIME) AS long_time,
				CAST(NULL AS TIME) AS null_time,
				CAST('2026-12-20 01:02:03' AS DATETIME) AS stamp`)
			if err != nil {
				t.Fatal(err)
			}
			zero := time.Date(1, time.January, 1, 0, 0, 0, 0, cfg.Loc)
			want := map[string]any{
				"clock_time":    zero.Add(12*time.Hour + 34*time.Minute + 56*time.Second),
				"negative_time": zero.Add(-25*time.Hour - 123456*time.Microsecond),
				"long_time":     zero.Add(123*time.Hour + 45*time.Minute),
				"null_time":     nil,
				"stamp":         time.Date(2026, time.December, 20, 1, 2, 3, 0, cfg.Loc),
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("Get() = %#v, want %#v", got, want)
			}
		})
	}
}
