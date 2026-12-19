package sqlmer

import (
	"fmt"
	"io"
	"maps"
	"reflect"
	"slices"
	"sync"

	"github.com/bunnier/sqlmer/sqlen"
	"github.com/cmstar/go-conv"
)

// DbClientEx 加强 DbClient。
//   - 提供 Must 版本的 API；
//   - 提供强类型的转化方法；
type DbClientEx struct {
	DbClient           // 原始的 DbClient 实例。
	Conv     conv.Conv // 为当前实例提供类型转换的 conv.Conv 实例。
}

var _ DbClient = (*DbClientEx)(nil)

// Extend 加强 DbClient ，提供强类型的转化方法。
func Extend(raw DbClient) *DbClientEx {
	// 提供 mysql 的 snake_case 名称的字段到 Go 的 CamelCase 字段的匹配。
	dbConv := conv.Conv{
		Conf: conv.Config{
			FieldMatcherCreator: &conv.SimpleMatcherCreator{
				Conf: conv.SimpleMatcherConfig{
					Tag:            "conv",
					CamelSnakeCase: true,
				},
			},
		},
	}
	return &DbClientEx{raw, dbConv}
}

// go-conv v0.6.6 的匹配器和跨客户端共享的 FieldWalker 都在首次匹配时
// 非同步地读取初始化状态。只串行预热，实际的列匹配和行转换无需持锁。
var matcherInitMu sync.Mutex

func initializedMatcher(creator *conv.SimpleMatcherCreator, typ reflect.Type) conv.FieldMatcher {
	matcher := creator.GetMatcher(typ)
	matcherInitMu.Lock()
	defer matcherInitMu.Unlock()
	matcher.MatchField("")
	return matcher
}

// matchStructColumns 只校验内置匹配器。自定义转换器有权自行解释整行数据。
func (c *DbClientEx) matchStructColumns(typ reflect.Type, columns []string) ([]reflect.StructField, error) {
	creator, ok := c.Conv.Conf.FieldMatcherCreator.(*conv.SimpleMatcherCreator)
	if !ok || len(c.Conv.Conf.CustomConverters) != 0 {
		return nil, nil
	}
	for typ != nil && typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}
	if typ == nil || typ.Kind() != reflect.Struct {
		return nil, nil
	}

	matcher := initializedMatcher(creator, typ)
	fields := make([]reflect.StructField, len(columns))
	for i, name := range columns {
		field, ok := matcher.MatchField(name)
		if !ok {
			continue
		}
		// go-conv v0.6.6 可能丢失嵌入结构体中带标签字段的父级索引。
		// 先确认一级索引确实指向匹配字段，避免越界或写入其他字段。
		if len(field.Index) == 1 && field.Tag != "" {
			index := field.Index[0]
			if index >= typ.NumField() || !reflect.DeepEqual(typ.Field(index), field) {
				return nil, fmt.Errorf("sqlmer: invalid field index for column %q in %s", name, typ)
			}
		}
		for j := range fields[:i] {
			if slices.Equal(field.Index, fields[j].Index) {
				return nil, fmt.Errorf("sqlmer: columns %q and %q both map to field %s.%s", columns[j], name, typ, field.Name)
			}
		}
		fields[i] = field
	}
	return fields, nil
}

// GetStruct 获取一行的查询结果，转化并填充到 ptr 。 ptr 必须是 struct 类型的指针。
// 若查询没有命中行，返回 ok=false ， ptr 不会被赋值。
// 默认匹配规则下，不同列名同时匹配同一字段时返回错误。
func (c *DbClientEx) GetStruct(ptr any, query string, args ...any) (ok bool, err error) {
	m, err := c.Get(query, args...)
	if err != nil {
		return false, err
	}

	if m == nil {
		return false, nil
	}

	if _, err := c.matchStructColumns(reflect.TypeOf(ptr), slices.Sorted(maps.Keys(m))); err != nil {
		return false, err
	}
	err = c.Conv.Convert(m, ptr)
	if err != nil {
		return false, err
	}

	return true, nil
}

// MustGetStruct 类似 GetStruct ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustGetStruct(ptr any, query string, args ...any) (ok bool) {
	ok, err := c.GetStruct(ptr, query, args...)
	if err != nil {
		panic(err)
	}
	return ok
}

// ScalarString 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
func (c *DbClientEx) ScalarString(query string, args ...any) (value *string, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil || v == nil {
		return
	}

	var res string
	err = c.Conv.Convert(v, &res)
	if err != nil {
		return
	}

	value = &res
	return
}

// MustScalarString 类似 ScalarString ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarString(query string, args ...any) (value *string, ok bool) {
	value, ok, err := c.ScalarString(query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarInt 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
func (c *DbClientEx) ScalarInt(query string, args ...any) (value *int, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil || v == nil {
		return
	}

	var res int
	err = c.Conv.Convert(v, &res)
	if err != nil {
		return
	}

	value = &res
	return
}

// MustScalarInt 类似 ScalarInt ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarInt(query string, args ...any) (value *int, ok bool) {
	value, ok, err := c.ScalarInt(query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarInt64 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
func (c *DbClientEx) ScalarInt64(query string, args ...any) (value *int64, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil || v == nil {
		return
	}

	var res int64
	err = c.Conv.Convert(v, &res)
	if err != nil {
		return
	}

	value = &res
	return
}

// MustScalarInt64 类似 ScalarInt64 ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarInt64(query string, args ...any) (value *int64, ok bool) {
	value, ok, err := c.ScalarInt64(query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarInt32 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
func (c *DbClientEx) ScalarInt32(query string, args ...any) (value *int32, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil || v == nil {
		return
	}

	var res int32
	err = c.Conv.Convert(v, &res)
	if err != nil {
		return
	}

	value = &res
	return
}

// MustScalarInt32 类似 ScalarInt32 ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarInt32(query string, args ...any) (value *int32, ok bool) {
	value, ok, err := c.ScalarInt32(query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarInt16 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
func (c *DbClientEx) ScalarInt16(query string, args ...any) (value *int16, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil || v == nil {
		return
	}

	var res int16
	err = c.Conv.Convert(v, &res)
	if err != nil {
		return
	}

	value = &res
	return
}

// MustScalarInt16 类似 ScalarInt16 ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarInt16(query string, args ...any) (value *int16, ok bool) {
	value, ok, err := c.ScalarInt16(query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarInt8 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
func (c *DbClientEx) ScalarInt8(query string, args ...any) (value *int8, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil || v == nil {
		return
	}

	var res int8
	err = c.Conv.Convert(v, &res)
	if err != nil {
		return
	}

	value = &res
	return
}

// MustScalarInt8 类似 ScalarInt8 ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarInt8(query string, args ...any) (value *int8, ok bool) {
	value, ok, err := c.ScalarInt8(query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarBool 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
func (c *DbClientEx) ScalarBool(query string, args ...any) (value *bool, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil || v == nil {
		return
	}

	var res bool
	err = c.Conv.Convert(v, &res)
	if err != nil {
		return
	}

	value = &res
	return
}

// MustScalarBool 类似 ScalarBool ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarBool(query string, args ...any) (value *bool, ok bool) {
	value, ok, err := c.ScalarBool(query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarFloat32 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
func (c *DbClientEx) ScalarFloat32(query string, args ...any) (value *float32, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil || v == nil {
		return
	}

	var res float32
	err = c.Conv.Convert(v, &res)
	if err != nil {
		return
	}

	value = &res
	return
}

// MustScalarFloat32 类似 ScalarFloat32 ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarFloat32(query string, args ...any) (value *float32, ok bool) {
	value, ok, err := c.ScalarFloat32(query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarFloat64 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
func (c *DbClientEx) ScalarFloat64(query string, args ...any) (value *float64, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil || v == nil {
		return
	}

	var res float64
	err = c.Conv.Convert(v, &res)
	if err != nil {
		return
	}

	value = &res
	return
}

// MustScalarFloat64 类似 ScalarFloat64 ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarFloat64(query string, args ...any) (value *float64, ok bool) {
	value, ok, err := c.ScalarFloat64(query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarType 查询第一行第一列，并返回目标类型的值。
// 若查询没有命中行，返回 nil 和 ok=false ；若有结果但值是 null ，则返回 nil 和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
//
// 例1，获取可空字段：
//
//	var s *string
//	v, ok, err := client.ScalarType(reflect.TypeOf(s), querySomeNullable)
//	if err != nil && ok {
//	  s = v.(*string)
//	}
//
// 例2，获取非空字段：
//
//	var s string
//	v, ok, err := client.ScalarType(reflect.TypeOf(s), querySomeNonNullable)
//	if err != nil && ok {
//	  s = v.(string)
//	}
func (c *DbClientEx) ScalarType(typ reflect.Type, query string, args ...any) (value any, ok bool, err error) {
	v, ok, err := c.Scalar(query, args...)
	if !ok || err != nil {
		return
	}

	value, err = c.Conv.ConvertType(v, typ)
	return
}

// MustScalarType 类似 ScalarType ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarType(typ reflect.Type, query string, args ...any) (value any, ok bool) {
	value, ok, err := c.ScalarType(typ, query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// ScalarOf 查询第一行第一列，并返回与 example 相同类型的值。
// 若查询没有命中行，返回空指针和 ok=false ；若有结果但值是 null ，则返回空指针和 ok=true 。
// 若值不是目标类型，则尝试转换类型。
//
// 下面两行代码等价：
//
//	client.ScalarOf("", query)
//	client.ScalarType(reflect.TypeOf(""), query)
func (c *DbClientEx) ScalarOf(example any, query string, args ...any) (value any, ok bool, err error) {
	exampleTyp := reflect.TypeOf(example)
	return c.ScalarType(exampleTyp, query, args...)
}

// MustScalarOf 类似 ScalarOf ，但出现错误时不返回 error ，而是 panic 。
func (c *DbClientEx) MustScalarOf(example any, query string, args ...any) (value any, ok bool, err error) {
	exampleTyp := reflect.TypeOf(example)
	value, ok, err = c.ScalarType(exampleTyp, query, args...)
	if err != nil {
		panic(err)
	}
	return
}

// 只对普通结构体或其一级指针直接填充字段。嵌入字段、多层指针和单个空列名
// 涉及 conv 的特殊规则，仍由它转换整行。
func (c *DbClientEx) listFields(elem, base reflect.Type, columns []string) ([]reflect.StructField, error) {
	fields, err := c.matchStructColumns(base, columns)
	if err != nil || fields == nil {
		return nil, err
	}
	if (elem.Kind() == reflect.Ptr && elem.Elem() != base) || (len(columns) == 1 && columns[0] == "") {
		return nil, nil
	}
	for i := range base.NumField() {
		if base.Field(i).Anonymous {
			return nil, nil
		}
	}
	return fields, nil
}

func (c *DbClientEx) fillListStruct(dst reflect.Value, fields []reflect.StructField, values []any) error {
	for i, field := range fields {
		if field.Index == nil {
			continue
		}
		value, err := c.Conv.ConvertType(values[i], field.Type)
		if err != nil {
			return fmt.Errorf("sqlmer: converting field %s: %w", field.Name, err)
		}
		if value != nil {
			dst.Field(field.Index[0]).Set(reflect.ValueOf(value))
		}
	}
	return nil
}

// ListType 将查询结果的每一行转换到指定类型。返回转换后的元素的列表，需给定列表中的元素的类型。若查询没有命中行，返回空集。
// 默认匹配规则下，多列同时匹配同一结构体字段时返回错误。
//
// 注意，给定的 elemTyp 是元素的类型，返回的则是该元素的 slice ：
//
//	list, err := ListType(reflect.TypeOf(0), query)
//	if err != nil {
//	  return err
//	}
//	infos := list.([]int)
func (c *DbClientEx) ListType(elemTyp reflect.Type, query string, args ...any) (any, error) {
	rows, err := c.Rows(query, args...)
	if err != nil {
		return nil, err
	}
	return c.scanList(rows, elemTyp)
}

// scanList 统一处理 ListType、ListOf 和泛型列表查询的映射、迭代和游标关闭。
func (c *DbClientEx) scanList(rows *sqlen.EnhanceRows, elemTyp reflect.Type) (result any, err error) {
	defer func() {
		if closeErr := rows.Close(); err == nil && closeErr != nil {
			result, err = nil, closeErr
		}
	}()

	underTyp := elemTyp
	for underTyp.Kind() == reflect.Ptr {
		underTyp = underTyp.Elem()
	}
	complex := !conv.IsSimpleType(underTyp)
	// 默认将 []byte 作为单列读取。已注册的自定义转换器沿用 ListOf 的整行输入。
	if underTyp == reflect.TypeFor[[]byte]() && len(c.Conv.Conf.CustomConverters) == 0 {
		complex = false
	}
	vList := reflect.MakeSlice(reflect.SliceOf(elemTyp), 0, 0)

	var fields []reflect.StructField
	for rows.Next() {
		if complex && vList.Len() == 0 {
			columns, err := rows.Columns()
			if err != nil {
				return nil, err
			}
			fields, err = c.listFields(elemTyp, underTyp, columns)
			if err != nil {
				return nil, err
			}
		}

		var row any
		if complex && fields == nil {
			row, err = rows.MapScan()
			if err != nil {
				return nil, err
			}
		} else {
			vals, err := rows.SliceScan()
			if err != nil {
				return nil, err
			}
			if fields != nil {
				dst := reflect.New(underTyp).Elem()
				if err := c.fillListStruct(dst, fields, vals); err != nil {
					return nil, err
				}
				if elemTyp.Kind() == reflect.Ptr {
					dst = dst.Addr()
				}
				vList = reflect.Append(vList, dst)
				continue
			}
			// 简单类型只转换第一列。
			row = vals[0]
		}

		item, err := c.Conv.ConvertType(row, elemTyp)
		if err != nil {
			return nil, err
		}

		value := reflect.ValueOf(item)
		if !value.IsValid() || !value.Type().AssignableTo(elemTyp) {
			return nil, fmt.Errorf("sqlmer: converter returned %T, want %v", item, elemTyp)
		}
		vList = reflect.Append(vList, value)
	}

	err = rows.Err()
	if err != nil && err != io.EOF {
		return nil, err
	}
	return vList.Interface(), nil
}

// MustListType 类似 ListType ，但出现错误时不返回 error ，而是 panic 。
//
// 注意，给定的 elemTyp 是元素的类型，返回的则是该元素的 slice ：
//
//	list := MustListType(reflect.TypeOf(0), query).([]int)
func (c *DbClientEx) MustListType(elemTyp reflect.Type, query string, args ...any) any {
	v, err := c.ListType(elemTyp, query, args...)
	if err != nil {
		panic(err)
	}
	return v
}

// ListOf 将查询结果的每一行转换到指定类型。返回转换后的元素的列表，需给定列表中的元素的类型。若查询没有命中行，返回空集。
//
// 注意，给定的 elemTyp 是元素的类型，返回的则是该元素的 slice ：
//
//	type Info struct { /* fields */ }
//	list, err := ListOf(new(Info), query)
//	if err != nil {
//	  return err
//	}
//	infos := list.([]*Info)
func (c *DbClientEx) ListOf(elemExample any, query string, args ...any) (any, error) {
	elemTyp := reflect.TypeOf(elemExample)
	return c.ListType(elemTyp, query, args...)
}

// MustListOf 类似 ListOf ，但出现错误时不返回 error ，而是 panic 。
//
//	type Info struct { /* fields */ }
//	list := MustListOf(new(Info), query).([]*Info)
func (c *DbClientEx) MustListOf(elemExample any, query string, args ...any) any {
	elemTyp := reflect.TypeOf(elemExample)
	v, err := c.ListType(elemTyp, query, args...)
	if err != nil {
		panic(err)
	}
	return v
}
