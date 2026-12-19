//go:build go1.27

package mysql_test

import (
	"testing"

	"github.com/bunnier/sqlmer/internal/testenv"
)

func TestGenericQueries(t *testing.T) {
	testenv.CheckGenericQueries(t, getMysqlClientOrSkip(t))
}
