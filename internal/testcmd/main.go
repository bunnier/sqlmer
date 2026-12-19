package main

import (
	"database/sql"
	"flag"
	"fmt"
	"log"

	"github.com/bunnier/sqlmer/internal/testenv"
	"github.com/bunnier/sqlmer/mssql"
	"github.com/bunnier/sqlmer/mysql"
	"golang.org/x/sync/errgroup"
)

var action string     // 行为。
var configFile string // 配置文件路径。

func init() {
	flag.StringVar(&action, "a", "", "execute action.")
	flag.StringVar(&configFile, "c", ".", "conf file path")
	flag.Parse()
}

// 这个 cmd 用于准备或销毁测试环境数据。
func main() {
	testenv.TryInitConfig(configFile)

	switch action {
	// 准备测试表。
	case "PREPARE":
		runSchemas(testenv.CreateMysqlSchema, testenv.CreateMssqlSchema)

	// 销毁测试表。
	case "CLEAN":
		runSchemas(testenv.DropMysqlSchema, testenv.DropMssqlSchema)

	default:
		log.Fatal("undefined action:" + action)
	}
}

// mysql 和 wrap 可以分别使用独立的测试库，旧配置仍只初始化一次。
func runSchemas(mysqlAction, mssqlAction func(*sql.DB) error) {
	var group errgroup.Group
	run := func(driver, dsn string, action func(*sql.DB) error) {
		group.Go(func() error {
			db, err := sql.Open(driver, dsn)
			if err != nil {
				return err
			}
			defer db.Close()
			return action(db)
		})
	}

	conf := testenv.TestConf
	run(mssql.DriverName, conf.SqlServer, mssqlAction)
	run(mysql.DriverName, conf.Mysql, mysqlAction)
	if conf.WrapMysql != "" && conf.WrapMysql != conf.Mysql {
		run(mysql.DriverName, conf.WrapMysql, mysqlAction)
	}
	if err := group.Wait(); err != nil {
		log.Fatal(err)
	}
	fmt.Println(action, "completed.")
}
