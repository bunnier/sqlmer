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

func TestListAs(t *testing.T) {
	c := getSqliteClientExForTest(t)
	const query = "SELECT id AS user_id, varcharTest AS display_name FROM go_TypeTest WHERE id IN (@ids) ORDER BY id"
	args := map[string]any{"ids": []int{1, 2}}
	want := []genericUser{{1, "行1"}, {2, "行2"}}
	got, err := c.ListAs[genericUser](query, args)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("list = %#v, %v", got, err)
	}
	ptrs := c.MustListAsContext[*genericUser](t.Context(), query, args)
	if !reflect.DeepEqual(ptrs, []*genericUser{&want[0], &want[1]}) {
		t.Fatalf("pointer list = %#v", ptrs)
	}
	if ids := c.MustListAs[int](query, args); !reflect.DeepEqual(ids, []int{1, 2}) {
		t.Fatalf("ids=%v", ids)
	}
	if empty, err := c.ListAsContext[genericUser](t.Context(), query, map[string]any{"ids": []int{}}); err != nil || empty == nil || len(empty) != 0 {
		t.Fatalf("empty list = %#v, %v", empty, err)
	}
	if nullable, err := c.ListAs[*int]("SELECT NULL UNION ALL SELECT 0"); err != nil || len(nullable) != 2 || nullable[0] != nil || nullable[1] == nil || *nullable[1] != 0 {
		t.Fatalf("nullable = %#v, %v", nullable, err)
	}
	if blobs, err := c.ListAs[[]byte]("SELECT x'' UNION ALL SELECT NULL UNION ALL SELECT x'42'"); err != nil || !reflect.DeepEqual(blobs, [][]byte{{}, nil, {0x42}}) {
		t.Fatalf("blobs = %#v, %v", blobs, err)
	}
}

func TestListAsErrors(t *testing.T) {
	c := getSqliteClientExForTest(t)
	if got, err := c.ListAs[int]("SELECT 1 UNION ALL SELECT 'bad'"); err == nil || got != nil {
		t.Errorf("partial conversion = %#v, %v", got, err)
	}
	if got, err := c.ListAs[genericUser]("SELECT 1 AS UserId, 2 AS user_id"); err == nil || got != nil {
		t.Errorf("ambiguous aliases = %#v, %v", got, err)
	}
	if got, err := c.ListAs[int]("SELECT 1 UNION ALL SELECT abs(-9223372036854775808)"); !errors.Is(err, sqlmer.ErrExecutingSql) || got != nil {
		t.Errorf("iteration = %#v, %v", got, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := c.ListAsContext[int](ctx, "SELECT 1"); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled: %v", err)
	}
	assertGenericPanic(t, func() { c.MustListAs[int]("SELECT @p1") }, sqlmer.ErrParseParamFailed)
}

func TestListAsCustomConversion(t *testing.T) {
	c := getSqliteClientExForTest(t)
	c.Conv.Conf.CustomConverters = []conv.ConvertFunc{
		func(src any, typ reflect.Type) (any, error) {
			if typ == reflect.TypeFor[genericUser]() {
				return genericUser{Name: src.(map[string]any)["label"].(string)}, nil
			}
			return nil, nil
		},
	}
	const query = "SELECT 'Alice' AS label"
	got, err := c.ListAs[genericUser](query)
	legacy, legacyErr := c.ListOf(genericUser{}, query)
	if err != nil || legacyErr != nil || !reflect.DeepEqual(got, []genericUser{{Name: "Alice"}}) || !reflect.DeepEqual(got, legacy) {
		t.Fatalf("ListAs = %#v, %v. ListOf = %#v, %v", got, err, legacy, legacyErr)
	}
}

func TestListAsCustomBinaryRow(t *testing.T) {
	c := binaryRowClient(t)
	got, err := c.ListAs[[]byte]("SELECT x'41' AS prefix, x'42' AS payload")
	if err != nil || !reflect.DeepEqual(got, [][]byte{{0x42}}) {
		t.Fatalf("ListAs custom converter received the wrong input: %#v, %v", got, err)
	}
}
