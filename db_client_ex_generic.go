//go:build go1.27

package sqlmer

import (
	"context"
	"fmt"
	"maps"
	"reflect"
	"slices"

	"github.com/bunnier/sqlmer/sqlen"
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

// ScalarAs 将第一行第一列转换为 T，返回值与 ScalarInt 等方法约定一致。
// 未命中时返回 (nil, false, nil)，命中 SQL NULL 时返回 (nil, true, nil)。
// hit 表示查询是否命中行，转换失败时仍为 true。
func (c *DbClientEx) ScalarAs[T any](query string, args ...any) (*T, bool, error) {
	return c.scalarAs[T](c.Scalar(query, args...))
}

// ScalarAsContext 与 ScalarAs 相同，使用调用方的上下文。
func (c *DbClientEx) ScalarAsContext[T any](ctx context.Context, query string, args ...any) (*T, bool, error) {
	return c.scalarAs[T](c.ScalarContext(ctx, query, args...))
}

func (c *DbClientEx) scalarAs[T any](raw any, hit bool, err error) (*T, bool, error) {
	if err != nil || !hit || raw == nil {
		return nil, hit, err
	}
	value, err := c.convertAs[T](raw)
	if err != nil {
		return nil, true, err
	}
	return &value, true, nil
}

// MustScalarAs 与 ScalarAs 相同，发生错误时 panic。
func (c *DbClientEx) MustScalarAs[T any](query string, args ...any) (*T, bool) {
	return mustAs(c.ScalarAs[T](query, args...))
}

// MustScalarAsContext 与 ScalarAsContext 相同，发生错误时 panic。
func (c *DbClientEx) MustScalarAsContext[T any](ctx context.Context, query string, args ...any) (*T, bool) {
	return mustAs(c.ScalarAsContext[T](ctx, query, args...))
}

// ListAs 将所有行映射为 []T，未命中时返回非 nil 的空切片。
// 结构体按列名映射，简单类型读取第一列。可空数字可使用 *int 等指针类型。
// []byte 默认读取第一列，注册自定义转换器时与 ListOf 一样传入整行。
func (c *DbClientEx) ListAs[T any](query string, args ...any) ([]T, error) {
	return c.listAs[T](c.Rows(query, args...))
}

// ListAsContext 与 ListAs 相同，使用调用方的上下文。
func (c *DbClientEx) ListAsContext[T any](ctx context.Context, query string, args ...any) ([]T, error) {
	return c.listAs[T](c.RowsContext(ctx, query, args...))
}

func (c *DbClientEx) listAs[T any](rows *sqlen.EnhanceRows, err error) ([]T, error) {
	if err != nil {
		return nil, err
	}
	result, err := c.scanList(rows, reflect.TypeFor[T]())
	if err != nil {
		return nil, err
	}
	// scanList 使用指定元素类型创建切片。
	return result.([]T), nil
}

// MustListAs 与 ListAs 相同，发生错误时 panic。
func (c *DbClientEx) MustListAs[T any](query string, args ...any) []T {
	list, err := c.ListAs[T](query, args...)
	if err != nil {
		panic(err)
	}
	return list
}

// MustListAsContext 与 ListAsContext 相同，发生错误时 panic。
func (c *DbClientEx) MustListAsContext[T any](ctx context.Context, query string, args ...any) []T {
	list, err := c.ListAsContext[T](ctx, query, args...)
	if err != nil {
		panic(err)
	}
	return list
}
