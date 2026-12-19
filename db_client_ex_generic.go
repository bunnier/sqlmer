//go:build go1.27

package sqlmer

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"
)

// GetAs 将第一行映射为 T（例如 User、*User 或 map[string]any）。
// 没有匹配行时返回 T 的零值、false 和 nil。读取第一列请使用 ScalarAs。
func (c *DbClientEx) GetAs[T any](query string, args ...any) (T, bool, error) {
	return c.getAs[T](c.Get(query, args...))
}

// GetAsContext 与 GetAs 相同，使用调用方的上下文。
func (c *DbClientEx) GetAsContext[T any](ctx context.Context, query string, args ...any) (T, bool, error) {
	return c.getAs[T](c.GetContext(ctx, query, args...))
}

func (c *DbClientEx) getAs[T any](row map[string]any, err error) (T, bool, error) {
	var zero T
	if err != nil || row == nil {
		return zero, false, err
	}
	if _, err := c.matchStructColumns(reflect.TypeFor[T](), slices.Sorted(maps.Keys(row))); err != nil {
		return zero, false, err
	}
	result, err := c.convertAs[T](row)
	return result, err == nil, err
}

// 使用实际目标类型，让 conv 处理指针和调用方设置的转换规则。
func (c *DbClientEx) convertAs[T any](raw any) (T, error) {
	var zero T
	typ := reflect.TypeFor[T]()
	value, err := c.Conv.ConvertType(raw, typ)
	if err != nil {
		return zero, err
	}
	result, ok := value.(T)
	if !ok {
		return zero, fmt.Errorf("sqlmer: converter returned %T, want %v", value, typ)
	}
	return result, nil
}

// MustGetAs 与 GetAs 相同，发生错误时 panic。
func (c *DbClientEx) MustGetAs[T any](query string, args ...any) (T, bool) {
	return mustAs(c.GetAs[T](query, args...))
}

// MustGetAsContext 与 GetAsContext 相同，发生错误时 panic。
func (c *DbClientEx) MustGetAsContext[T any](ctx context.Context, query string, args ...any) (T, bool) {
	return mustAs(c.GetAsContext[T](ctx, query, args...))
}

func mustAs[T any](value T, hit bool, err error) (T, bool) {
	if err != nil {
		panic(err)
	}
	return value, hit
}
