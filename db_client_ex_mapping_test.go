package sqlmer_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/cmstar/go-conv"
)

func TestStructColumnsRejectAmbiguousAliases(t *testing.T) {
	c := getSqliteClientExForTest(t)
	type user struct{ UserId int64 }
	for _, query := range []string{
		"SELECT 1 AS UserId, 2 AS user_id",
		"SELECT 2 AS user_id, 1 AS UserId",
	} {
		u := user{UserId: 3}
		ok, err := c.GetStruct(&u, query)
		if ok || err == nil || !strings.Contains(err.Error(), "user_id") || u.UserId != 3 {
			t.Errorf("GetStruct(%q): result=%v ok=%t err=%v", query, u, ok, err)
		}
		if v, err := c.ListOf(new(user), query); err == nil || !strings.Contains(err.Error(), "user_id") || v != nil {
			t.Errorf("ListOf(%q): result=%v err=%v", query, v, err)
		}
	}

	type tagged struct {
		Id int64 `conv:"user_id"`
	}
	if _, err := c.ListOf(tagged{}, "SELECT 1 AS UserId, 2 AS user_id"); err == nil {
		t.Fatal("expected a conflict for tagged field")
	}
}

func TestStructColumnsRespectCustomConversion(t *testing.T) {
	c := getSqliteClientExForTest(t)
	type user struct{ UserId int64 }
	const query = "SELECT 1 AS UserId, 2 AS user_id"
	c.Conv.Conf.CustomConverters = []conv.ConvertFunc{
		func(src any, typ reflect.Type) (any, error) {
			if typ == reflect.TypeFor[user]() {
				m := src.(map[string]any)
				return user{UserId: m["user_id"].(int64)}, nil
			}
			return nil, nil
		},
	}
	var u user
	if ok, err := c.GetStruct(&u, query); !ok || err != nil || u.UserId != 2 {
		t.Errorf("GetStruct: result=%v ok=%t err=%v", u, ok, err)
	}
	if list, err := c.ListOf(user{}, query); err != nil || !reflect.DeepEqual(list, []user{{UserId: 2}}) {
		t.Errorf("ListOf: result=%v err=%v", list, err)
	}
}

func TestStructColumnsInvalidEmbeddedTag(t *testing.T) {
	c := getSqliteClientExForTest(t)
	type Profile struct {
		Id   int64
		Name string `conv:"user_name"`
	}
	type user struct{ *Profile }

	const query = "SELECT 'Alice' AS user_name"
	var dst user
	if ok, err := c.GetStruct(&dst, query); err == nil || ok || dst.Profile != nil {
		t.Fatalf("invalid embedded field should fail before assignment: %#v, %v, %v", dst, ok, err)
	}
	if rows, err := c.ListOf(user{}, query); err == nil || rows != nil {
		t.Fatalf("invalid embedded field should fail before assignment: %#v, %v", rows, err)
	}
}
