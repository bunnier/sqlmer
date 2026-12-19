package mssql

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"

	"github.com/bunnier/sqlmer"
	"github.com/bunnier/sqlmer/internal/sqlscan"

	_ "github.com/denisenkom/go-mssqldb"
)

// DriverName 是 SqlServer 驱动名称。
const DriverName = "sqlserver"

var _ sqlmer.DbClient = (*MsSqlDbClient)(nil)

// MsSqlDbClient 是针对 SqlServer 的 DbClient 实现。
type MsSqlDbClient struct {
	*sqlmer.AbstractDbClient
}

// NewMsSqlDbClient 用于创建一个 MsSqlDbClient。
func NewMsSqlDbClient(dsn string, options ...sqlmer.DbClientOption) (*MsSqlDbClient, error) {
	fixedOptions := []sqlmer.DbClientOption{
		sqlmer.WithDsn(DriverName, dsn),
		sqlmer.WithUnifyDataTypeFunc(unifyDataType),
		sqlmer.WithBindArgsFunc(bindArgs), // SqlServer 要支持命名参数，需要定制一个参数解析函数。
	}
	options = append(fixedOptions, options...) // 用户自定义选项放后面，以覆盖默认。

	config, err := sqlmer.NewDbClientConfig(options...)
	if err != nil {
		return nil, err
	}

	internalDbClient, err := sqlmer.NewAbstractDbClient(config)
	if err != nil {
		return nil, err
	}

	return &MsSqlDbClient{internalDbClient}, nil
}

// unifyDataType 用于统一数据类型。
func unifyDataType(columnType *sql.ColumnType, dest *any) {
	switch columnType.DatabaseTypeName() {
	case "DECIMAL", "SMALLMONEY", "MONEY":
		switch v := (*dest).(type) {
		case []byte:
			if v == nil {
				*dest = nil
				break
			}
			*dest = string(v)
		case *string:
			*dest = v
		}

	case "VARBINARY", "BINARY":
		switch v := (*dest).(type) {
		case []byte:
			if v == nil { // 将 nil 的切片转为无类型 nil。
				*dest = nil
				break
			}
		}
	}
}

// bindArgs 用于对 sql 语句和参数进行预处理。
// 第一个参数如果是 map，且仅且只有一个参数的情况下，做命名参数处理；其余情况做位置参数处理。
func bindArgs(sqlText string, args ...any) (string, []any, error) {
	var params map[string]any

	if len(args) == 0 {
		return sqlText, args, nil
	}

	// 多个参数的情况，必然是索引参数，反之则为命名参数。
	if len(args) > 1 || reflect.ValueOf(args[0]).Kind() != reflect.Map {
		// 下面循环用于判断参数中是否有需要展开的参数。
		var hasSliceParam bool
		for i := 0; i < len(args); i++ {
			paramValue := reflect.ValueOf(args[i])
			if (paramValue.Kind() == reflect.Slice || paramValue.Kind() == reflect.Array) && !paramValue.Type().ConvertibleTo(reflect.TypeOf([]byte{})) {
				hasSliceParam = true
				break
			}
		}

		// 如果没有需要展开的参数，索引参数可以直接交给驱动执行。
		if !hasSliceParam {
			return sqlText, args, nil
		}

		// 有需要展开的参数，将所有参数转为 map 类型，走下面命名参数的逻辑。
		params = make(map[string]any, len(args))
		for i := 0; i < len(args); i++ {
			params[fmt.Sprintf("p%d", i+1)] = args[i] // 索引从 1 开始。
		}
	} else {
		params = args[0].(map[string]any) // 本来就是命名参数传参。
	}

	return extendInParams(sqlText, params)
}

// extendInParams 用于处理 SQL IN 子句的参数展开
// 将切片类型的参数展开为多个参数。
func extendInParams(sqlText string, params map[string]any) (string, []any, error) {
	var newParams []any = make([]any, 0, len(params))
	var newSqlBuilder strings.Builder

	hasParam := map[string]struct{}{}
	last := 0
	for start, end := range sqlscan.SQLServer.Parameters(sqlText) {
		if sqlText[start:end] == "@@" {
			continue // 保留 SQL Server 系统变量。
		}
		newSqlBuilder.WriteString(sqlText[last:start])
		last = end
		paramName := sqlText[start+1 : end]
		param, ok := params[paramName]
		if !ok {
			return "", nil, fmt.Errorf("%w: missing @%s", sqlmer.ErrParseParamFailed, paramName)
		}
		paramValue := reflect.ValueOf(param)

		// 处理需要展开的参数。
		_, hasThisParam := hasParam[paramName]
		if (paramValue.Kind() == reflect.Slice || paramValue.Kind() == reflect.Array) &&
			!paramValue.Type().ConvertibleTo(reflect.TypeOf([]byte{})) {
			paramLen := paramValue.Len()
			if paramLen == 0 {
				if !sqlscan.SQLServer.InList(sqlText, start, end) {
					return "", nil, fmt.Errorf("%w: empty slice outside IN list for @%s", sqlmer.ErrParseParamFailed, paramName)
				}
				newSqlBuilder.WriteString("NULL")
				continue
			}

			for j := 0; j < paramLen; j++ {
				if j != 0 {
					newSqlBuilder.WriteByte(',')
				}

				// 生成展开参数的参数占位符。
				newParamName := fmt.Sprintf("%s_%d", paramName, j)
				newSqlBuilder.WriteByte('@')
				newSqlBuilder.WriteString(newParamName)

				// 只在参数首次出现时添加到参数列表。
				if !hasThisParam {
					newParams = append(newParams, sql.Named(newParamName, paramValue.Index(j).Interface()))
				}
			}
		} else {
			// 处理非切片类型参数
			newSqlBuilder.WriteRune('@')
			newSqlBuilder.WriteString(paramName)

			// 只在参数首次出现时添加到参数列表。
			if !hasThisParam {
				newParams = append(newParams, sql.Named(paramName, param))
			}
		}

		hasParam[paramName] = struct{}{}
	}
	newSqlBuilder.WriteString(sqlText[last:])
	return newSqlBuilder.String(), newParams, nil
}
