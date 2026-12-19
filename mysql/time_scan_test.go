package mysql

import (
	"testing"
	"time"
)

func TestMySQLTimeScan(t *testing.T) {
	var value mysqlTime
	for _, tc := range []struct {
		src  any
		want time.Duration
	}{
		{[]byte("12:34:56.123456"), 12*time.Hour + 34*time.Minute + 56*time.Second + 123456*time.Microsecond},
		{"-00:00:00.000001", -time.Microsecond},
		{"838:59:59", 838*time.Hour + 59*time.Minute + 59*time.Second},
		{"00:00:00", 0},
		{nil, 0},
	} {
		if err := value.Scan(tc.src); err != nil || value.valid != (tc.src != nil) || value.elapsed != tc.want {
			t.Fatalf("Scan(%v) = %#v, %v", tc.src, value, err)
		}
	}
	if err := value.Scan("invalid"); err == nil {
		t.Fatal("expected a scan error for invalid TIME")
	}
}
