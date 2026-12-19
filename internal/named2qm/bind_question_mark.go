// Package named2qm 提供了对 SQL 命名参数解析为 ? 占位符 SQL 的支持（用于：MySQL、SQLite 等使用 ? 占位符的驱动）。
package named2qm

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/bunnier/sqlmer"
	"github.com/bunnier/sqlmer/internal/sqlscan"
)

// 是 SQL 命名参数解析后的结果。
type ParsedResult struct {
	Sql     string   // 处理后的 SQL 语句。
	Names   []string // 原语句中用到的命名参数集合（没有去重逻辑，如果有同名参数，会有多项）。
	offsets []int    // 与 Names 一一对应，只记录由命名参数生成的问号。
}

// QuestionMarkSqlBinder 是支持 ? 占位符驱动的命名参数绑定器。
type QuestionMarkSqlBinder struct {
	cache   *twoGenCache
	dialect sqlscan.Dialect
}

// NewQuestionMarkSqlBinder 用于创建一个带有独立缓存的绑定器。
func NewQuestionMarkSqlBinder(cacheCapacity int) (*QuestionMarkSqlBinder, error) {
	if cacheCapacity <= 0 {
		return nil, fmt.Errorf("cache capacity must be greater than 0")
	}

	return &QuestionMarkSqlBinder{
		cache: newTwoGenCache(cacheCapacity),
	}, nil
}

// NewMySQLBinder 使用独立缓存，避免同一条 SQL 在 MySQL 与 SQLite 中对注释的解析互相干扰。
func NewMySQLBinder(cacheCapacity int) (*QuestionMarkSqlBinder, error) {
	binder, err := NewQuestionMarkSqlBinder(cacheCapacity)
	if err != nil {
		return nil, err
	}
	binder.dialect = sqlscan.MySQL
	return binder, nil
}

var mysqlBinder = &QuestionMarkSqlBinder{
	cache:   newTwoGenCache(_DefaultCacheCapacity),
	dialect: sqlscan.MySQL,
}

// BindMySQLArgs 使用 MySQL 的注释及引号规则绑定参数。
func BindMySQLArgs(sqlText string, args ...any) (string, []any, error) {
	return mysqlBinder.BindQuestionMarkArgs(sqlText, args...)
}

// defaultQuestionMarkBinder 是默认的包级绑定器。
var defaultQuestionMarkBinder = &QuestionMarkSqlBinder{
	cache: parsedSqlCache,
}

// 分析 SQL 语句，提取用到的命名参数名称（按顺序），并将 @ 占位参数转换为驱动支持的 ? 形式。
// 结果会被缓存以提升重复调用性能；无命名参数的 SQL 不写入缓存，以防止动态拼接语句导致内存无限增长。
func ParseNamedSqlToQuestionMark(sqlText string) ParsedResult {
	return defaultQuestionMarkBinder.ParseNamedSqlToQuestionMark(sqlText)
}

// ParseNamedSqlToQuestionMark 分析 SQL 语句，提取用到的命名参数名称（按顺序），并将 @ 占位参数转换为驱动支持的 ? 形式。
// 结果会被缓存以提升重复调用性能；无命名参数的 SQL 不写入缓存，以防止动态拼接语句导致内存无限增长。
func (binder *QuestionMarkSqlBinder) ParseNamedSqlToQuestionMark(sqlText string) ParsedResult {
	// 如果缓存中有数据，直接返回。
	if cacheResult, ok := binder.cache.load(sqlText); ok {
		return cacheResult
	}

	var parsedResult ParsedResult
	var fixed strings.Builder
	last := 0
	for start, end := range binder.dialect.Parameters(sqlText) {
		fixed.WriteString(sqlText[last:start])
		last = end
		if sqlText[start:end] == "@@" {
			fixed.WriteByte('@')
			continue
		}
		parsedResult.Names = append(parsedResult.Names, sqlText[start+1:end])
		parsedResult.offsets = append(parsedResult.offsets, fixed.Len())
		fixed.WriteByte('?')
	}
	if last == 0 {
		// 没有参数或 @@ 转义时可直接返回原文。
		return ParsedResult{Sql: sqlText}
	}
	fixed.WriteString(sqlText[last:])
	parsedResult.Sql = fixed.String()
	// 无命名参数的 SQL 通常是动态拼接的语句，跳过缓存以防止内存无限增长。
	if len(parsedResult.Names) > 0 {
		binder.cache.store(sqlText, parsedResult)
	}
	return parsedResult
}

// 对使用 ? 占位符的驱动（如 MySQL、SQLite）做参数预处理。
// 若唯一参数为 map，则按 SQL 中的 @name 顺序绑定；否则按 @p1、@p2 形式从 args 切片取位置参数。
func BindQuestionMarkArgs(sqlText string, args ...any) (string, []any, error) {
	return defaultQuestionMarkBinder.BindQuestionMarkArgs(sqlText, args...)
}

// BindQuestionMarkArgs 对使用 ? 占位符的驱动（如 MySQL、SQLite）做参数预处理。
// 若唯一参数为 map，则按 SQL 中的 @name 顺序绑定；否则按 @p1、@p2 形式从 args 切片取位置参数。
func (binder *QuestionMarkSqlBinder) BindQuestionMarkArgs(sqlText string, args ...any) (string, []any, error) {
	namedParsedResult := binder.ParseNamedSqlToQuestionMark(sqlText)
	parsedNames := len(namedParsedResult.Names)
	argsCount := len(args)
	resultArgs := make([]any, 0, parsedNames)

	// map 按返回的 paramNames 顺序整理一个 slice 返回。
	if argsCount == 1 && reflect.ValueOf(args[0]).Kind() == reflect.Map {
		mapArgs := args[0].(map[string]any)
		for _, paramName := range namedParsedResult.Names { // 这里通过从 SQL 解析出来的参数名去取参数，刚好也解决了参数重复使用的问题。
			if value, ok := mapArgs[paramName]; ok {
				resultArgs = append(resultArgs, value)
			} else {
				return "", nil, fmt.Errorf("%w:\nlack of parameter\nsql = %s", sqlmer.ErrParseParamFailed, namedParsedResult.Sql)
			}
		}
		return namedParsedResult.extendInParams(resultArgs, binder.dialect)
	}

	// slice 语句中使用的顺序未必是递增的，且可能重复引用同一个索引，所以这里也需要整理顺序。
	for _, paramName := range namedParsedResult.Names {
		if paramName[0] != 'p' { // 要求数字参数的格式为 @p1....@pN。
			return "", nil, fmt.Errorf("%w: parsing parameter failed\nsql = %s", sqlmer.ErrParseParamFailed, namedParsedResult.Sql)
		}

		index, err := strconv.Atoi(paramName[1:]) // 取出索引值。
		if err != nil {
			return "", nil, fmt.Errorf("%w: parsing parameter failed\nsql = %s", sqlmer.ErrParseParamFailed, namedParsedResult.Sql)
		}

		index-- // 占位符从 1 开始，转成索引，需要 -1。

		if index < 0 { // 数字参数的数值从 1 开始，而不是 0，因此不会是负数。
			return "", nil, fmt.Errorf("%w: index must start at 1\nsql = %s", sqlmer.ErrParseParamFailed, namedParsedResult.Sql)
		}

		if index >= argsCount { // 索引值超过参数数量了。
			return "", nil, fmt.Errorf("%w: parameter index out of args range\nsql = %s", sqlmer.ErrParseParamFailed, namedParsedResult.Sql)
		}

		resultArgs = append(resultArgs, args[index])
	}

	return namedParsedResult.extendInParams(resultArgs, binder.dialect)
}

// extendInParams 处理 SQL IN 子句的参数展开，将切片类型的参数展开为多个问号占位符。
func (parsed ParsedResult) extendInParams(params []any, dialect sqlscan.Dialect) (string, []any, error) {
	// 复用解析阶段记录的位置，避免把注释或字符串里的 ? 当成参数。
	var fixed strings.Builder
	var expanded []any
	last, copied := 0, 0
	for i, param := range params {
		value := reflect.ValueOf(param)
		if (value.Kind() != reflect.Slice && value.Kind() != reflect.Array) || value.Type().ConvertibleTo(reflect.TypeOf([]byte{})) {
			continue
		}

		if expanded == nil {
			// 用首个切片的长度估算最终容量，避免大型 IN 列表反复扩容。
			expanded = make([]any, 0, len(params)+value.Len()-1)
		}
		offset := parsed.offsets[i]
		fixed.WriteString(parsed.Sql[last:offset])
		last = offset + 1
		expanded = append(expanded, params[copied:i]...)
		copied = i + 1
		if value.Len() == 0 {
			if !dialect.InList(parsed.Sql, offset, offset+1) {
				return "", nil, fmt.Errorf("%w: empty slice outside IN list for @%s", sqlmer.ErrParseParamFailed, parsed.Names[i])
			}
			fixed.WriteString("NULL")
			continue
		}
		fixed.WriteByte('?')
		fixed.WriteString(strings.Repeat(",?", value.Len()-1))
		for j := 0; j < value.Len(); j++ {
			expanded = append(expanded, value.Index(j).Interface())
		}
	}
	if expanded == nil {
		return parsed.Sql, params, nil
	}
	fixed.WriteString(parsed.Sql[last:])
	return fixed.String(), append(expanded, params[copied:]...), nil
}
