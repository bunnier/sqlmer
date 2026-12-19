package sqlmer_test

import "testing"

func TestTypedScalarsPreserveNull(t *testing.T) {
	c := getSqliteClientExForTest(t)
	checkScalarNull(t, c.ScalarString)
	checkScalarNull(t, c.ScalarInt)
	checkScalarNull(t, c.ScalarInt64)
	checkScalarNull(t, c.ScalarInt32)
	checkScalarNull(t, c.ScalarInt16)
	checkScalarNull(t, c.ScalarInt8)
	checkScalarNull(t, c.ScalarBool)
	checkScalarNull(t, c.ScalarFloat32)
	checkScalarNull(t, c.ScalarFloat64)

	if v, ok := c.MustScalarInt("SELECT 0"); !ok || v == nil || *v != 0 {
		t.Fatalf("zero: value=%v ok=%t", v, ok)
	}
	if v, ok := c.MustScalarString("SELECT ''"); !ok || v == nil || *v != "" {
		t.Fatalf("empty string: value=%v ok=%t", v, ok)
	}
}

func checkScalarNull[T any](t *testing.T, scalar func(string, ...any) (*T, bool, error)) {
	t.Helper()
	if v, ok, err := scalar("SELECT NULL"); err != nil || !ok || v != nil {
		t.Errorf("NULL: value=%T(%v) ok=%t err=%v", v, v, ok, err)
	}
	if v, ok, err := scalar("SELECT NULL WHERE 0"); err != nil || ok || v != nil {
		t.Errorf("no rows: value=%T(%v) ok=%t err=%v", v, v, ok, err)
	}
}
