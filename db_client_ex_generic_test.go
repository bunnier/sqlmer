//go:build go1.27

package sqlmer_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/bunnier/sqlmer"
	"github.com/cmstar/go-conv"
)

type genericUser struct {
	UserId int64
	Name   string `conv:"display_name"`
}

func TestGetAs(t *testing.T) {
	c := getSqliteClientExForTest(t)
	const q = "SELECT id AS user_id, varcharTest AS display_name FROM go_TypeTest WHERE id=@id"
	args := map[string]any{"id": 1}
	want := genericUser{1, "行1"}
	user, ok, err := c.GetAs[genericUser](q, args)
	if err != nil || !ok || user != want {
		t.Fatalf("GetAs = %#v, %v, %v", user, ok, err)
	}
	ptr, ok := c.MustGetAsContext[*genericUser](t.Context(), q, args)
	if !ok || ptr == nil || *ptr != want {
		t.Fatalf("pointer = %#v, %v", ptr, ok)
	}
	m, ok := c.MustGetAs[map[string]any](q, args)
	if !ok || m["user_id"] != int64(1) || m["display_name"] != "行1" {
		t.Fatalf("map = %#v, %v", m, ok)
	}
	if got, hit, err := c.GetAs[genericUser](q, map[string]any{"id": -1}); err != nil || hit || got != (genericUser{}) {
		t.Fatalf("missing = %#v, %v, %v", got, hit, err)
	}
	if got, hit := c.MustGetAs[*genericUser](q, map[string]any{"id": -1}); hit || got != nil {
		t.Fatalf("missing pointer = %#v, %v", got, hit)
	}
}

func TestGetAsErrors(t *testing.T) {
	c := getSqliteClientExForTest(t)
	for _, query := range []string{"SELECT 'x' AS user_id", "SELECT 1 AS UserId, 2 AS user_id"} {
		if got, ok, err := c.GetAs[genericUser](query); err == nil || ok || got != (genericUser{}) {
			t.Errorf("query %q = %#v, %v, %v", query, got, ok, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := c.GetAsContext[genericUser](ctx, "SELECT 1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
	if _, _, err := c.GetAs[genericUser]("SELECT @id", map[string]any{}); !errors.Is(err, sqlmer.ErrParseParamFailed) {
		t.Fatalf("binding: %v", err)
	}
	assertGenericPanic(t, func() { c.MustGetAs[genericUser]("SELECT * FROM no_such_table") }, sqlmer.ErrExecutingSql)
}

func TestGetAsCustomConversion(t *testing.T) {
	c := getSqliteClientExForTest(t)
	c.Conv.Conf.CustomConverters = []conv.ConvertFunc{
		func(src any, typ reflect.Type) (any, error) {
			if typ == reflect.TypeFor[genericUser]() {
				return genericUser{Name: src.(map[string]any)["alias"].(string)}, nil
			}
			return nil, nil
		},
	}
	user, ok, err := c.GetAs[genericUser]("SELECT 'Alice' AS alias")
	if err != nil || !ok || user.Name != "Alice" {
		t.Fatalf("custom = %#v, %v, %v", user, ok, err)
	}
}

func assertGenericPanic(t *testing.T, run func(), want error) {
	t.Helper()
	defer func() {
		if err, ok := recover().(error); !ok || !errors.Is(err, want) {
			t.Errorf("panic = %v, want %v", err, want)
		}
	}()
	run()
}

func TestScalarAs(t *testing.T) {
	c := getSqliteClientExForTest(t)
	type userID int64
	id, ok, err := c.ScalarAs[userID]("SELECT @p1, 'ignored'", "42")
	if err != nil || !ok || id == nil || *id != 42 {
		t.Fatalf("id=%v, ok=%v, err=%v", id, ok, err)
	}
	if v, hit := c.MustScalarAs[int]("SELECT 0"); !hit || v == nil || *v != 0 {
		t.Fatalf("zero = %v, %v", v, hit)
	}
	if v, hit := c.MustScalarAsContext[int](t.Context(), "SELECT NULL"); !hit || v != nil {
		t.Fatalf("NULL = %v, %v", v, hit)
	}
	if v, hit, err := c.ScalarAs[int]("SELECT 0 WHERE 0"); err != nil || hit || v != nil {
		t.Fatalf("missing = %v, %v, %v", v, hit, err)
	}
	v, hit, err := c.ScalarAsContext[[]byte](t.Context(), "SELECT x''")
	if err != nil || !hit || v == nil || *v == nil || len(*v) != 0 {
		t.Fatalf("empty bytes = %v, %v, %v", v, hit, err)
	}
	if s, hit := c.MustScalarAs[string]("SELECT ''"); !hit || s == nil || *s != "" {
		t.Fatalf("empty string = %v, %v", s, hit)
	}
}

func TestScalarAsErrors(t *testing.T) {
	c := getSqliteClientExForTest(t)
	if v, hit, err := c.ScalarAs[int8]("SELECT 999"); err == nil || v != nil || !hit {
		t.Fatalf("overflow = %v, %v, %v", v, hit, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := c.ScalarAsContext[string](ctx, "SELECT 1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancel: %v", err)
	}
	assertGenericPanic(t, func() { c.MustScalarAs[int]("SELECT @p1") }, sqlmer.ErrParseParamFailed)
}
