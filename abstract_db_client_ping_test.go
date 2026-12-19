package sqlmer

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"testing"
	"time"
)

type failingPingDriver struct {
	driver.Conn
	closed bool
	err    error
}

func (d *failingPingDriver) Open(string) (driver.Conn, error) { return d, nil }
func (d *failingPingDriver) Ping(context.Context) error       { return d.err }
func (d *failingPingDriver) Close() error {
	d.closed = true
	return nil
}

func TestFailedPingClosesNewPool(t *testing.T) {
	d := &failingPingDriver{err: errors.New("ping failed")}
	name := fmt.Sprintf("sqlmer_ping_%p", d)
	sql.Register(name, d)
	cfg, err := NewDbClientConfig(WithDsn(name, "test"), WithPingCheck(true), WithConnTimeout(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewAbstractDbClient(cfg); !errors.Is(err, d.err) {
		t.Fatalf("startup error = %v, want ping failure", err)
	}
	if !d.closed {
		t.Fatal("failed ping left a connection open")
	}
}
