package sqlen

import (
	"context"
	"database/sql"
	"reflect"
	"sync"
)

// 用于统一不同驱动在 Go 中的映射类型。
type UnifyDataTypeFn func(columnType *sql.ColumnType, dest *any)

// GetScanTypeFunc 用于根据列的类型信息获取一个能用于 Scan 的 Go 类型。
type GetScanTypeFunc func(columnType *sql.ColumnType) reflect.Type

// EnhanceRows 用于在 Enhanced 方法中替换元生的 sql.Rows。
type EnhanceRows struct {
	*sql.Rows
	tx            *TxEnhance
	getScanTypeFn GetScanTypeFunc // 用于获取用于 Scan 的数据类型。
	unifyDataType UnifyDataTypeFn
	wrapErr       ErrWrapper
	cancel        context.CancelFunc
	nextMu        sync.Mutex // 事务切换时保存 Err 不能与最后一次 Next 并发。
	errAtClose    *error

	columnMetaSlice []columnMeta // 用于对列的元数据做缓存。
	scanDest        []any        // 当前结果集复用的 Scan 参数，不返回给调用方。

	err error // 仅缓存 Rows.Err() 返回的迭代错误包装。
}

type columnMeta struct {
	colType  *sql.ColumnType // 列类型。
	scanType reflect.Type    // 用于 Scan 的类型。
}

// ErrWrapper 用于对延迟暴露的查询错误进行统一包装。
type ErrWrapper func(error) error

// SetErrWrapper 用于为延迟暴露的错误注入统一包装逻辑。
func (rs *EnhanceRows) SetErrWrapper(wrapper ErrWrapper) {
	rs.wrapErr = wrapper
}

func (rs *EnhanceRows) wrap(err error) error {
	if err == nil {
		return nil
	}
	if rs.wrapErr == nil {
		return err
	}
	return rs.wrapErr(err)
}

// 初始化查询列的元数据。
func (rs *EnhanceRows) initColumns() error {
	if rs.columnMetaSlice != nil {
		return nil
	}

	if colTypes, err := rs.ColumnTypes(); err != nil {
		return err
	} else {
		rs.columnMetaSlice = make([]columnMeta, len(colTypes))
		rs.scanDest = make([]any, len(colTypes))
		for i, cType := range colTypes {
			rs.columnMetaSlice[i] = columnMeta{cType, unifyScanType(rs.getScanTypeFn(cType), cType)}
		}
	}
	return nil
}

// Scan 将当前行填充到目标变量中；转换错误仅通过返回值报告，不影响 Err 或后续扫描。
func (rs *EnhanceRows) Scan(dest ...any) error {
	return rs.wrap(rs.Rows.Scan(dest...))
}

// MapScan 用于把一行数据填充到 map 中。
func (rs *EnhanceRows) MapScan() (map[string]any, error) {
	if sliceRes, err := rs.SliceScan(); err != nil {
		return nil, err
	} else {
		res := make(map[string]any, len(sliceRes))
		for i, columnMeta := range rs.columnMetaSlice {
			res[columnMeta.colType.Name()] = sliceRes[i]
		}
		return res, nil
	}
}

// SliceScan 用 Slice 的方式返回一行数据。
func (rs *EnhanceRows) SliceScan() ([]any, error) {
	if err := rs.initColumns(); err != nil {
		return nil, rs.wrap(err)
	}

	// 每行独立持有返回值，复用参数切片时不能继续引用前一行或扫描失败的临时值。
	dest := make([]any, len(rs.columnMetaSlice))
	defer clear(rs.scanDest)
	for i, col := range rs.columnMetaSlice {
		if col.scanType == reflect.TypeFor[any]() {
			rs.scanDest[i] = &dest[i]
		} else {
			// 自定义 Scanner 可能复用内部缓冲区，仍然为每行创建独立目标。
			rs.scanDest[i] = reflect.New(col.scanType).Interface()
		}
	}
	if err := rs.Scan(rs.scanDest...); err != nil {
		return nil, err
	}

	for i, col := range rs.columnMetaSlice {
		if col.scanType != reflect.TypeFor[any]() {
			dest[i] = reflect.ValueOf(rs.scanDest[i]).Elem().Interface()
		}

		// 注意：根据 sql.RawBytes 类型的定义，database/sql 的有效性仅在下一次 Scan 或 Close 之前。
		// 如果将该 sql.RawBytes 直接向上层暴露，会因为之后被覆写，导致数据损坏。
		// 因此这里必须对 sql.RawBytes 做一次 deep copy，将数据拷贝到独立内存中。
		if raw, ok := dest[i].(sql.RawBytes); ok {
			if raw == nil {
				dest[i] = nil
			} else {
				frozen := make(sql.RawBytes, len(raw))
				copy(frozen, raw)
				dest[i] = frozen
			}
		}

		extractNullableColumnValue(col.colType, &dest[i]) // 进行统一的空值处理逻辑。
		if dest[i] != nil {
			rs.unifyDataType(col.colType, &dest[i]) // 进行数据库定制的类型处理。
		}
	}

	return dest, nil
}

// Err 返回迭代过程中发生的错误；Scan 的转换错误由 Scan 自身返回。
func (r *EnhanceRows) Err() error {
	if r.err != nil {
		return r.err
	}
	r.nextMu.Lock()
	final := r.errAtClose
	r.nextMu.Unlock()
	if final != nil {
		r.err = r.wrap(*final)
	} else {
		r.err = r.wrap(r.Rows.Err())
	}
	return r.err
}

// Close 关闭游标，并对关闭过程中暴露的错误做统一包装。
func (r *EnhanceRows) Close() error {
	if r.Rows == nil {
		return nil
	}
	err := r.Rows.Close()
	r.release()
	return r.wrap(err)
}

func (r *EnhanceRows) release() {
	if r.tx != nil {
		r.tx.mu.Lock()
		delete(r.tx.openRows, r.Rows)
		r.tx.mu.Unlock()
	}
	if r.cancel != nil {
		r.cancel()
	}
}

// Next 仅在最后一个结果集读完时释放游标，不能提前消费下一个结果集。
func (r *EnhanceRows) Next() bool {
	r.nextMu.Lock()
	next := r.Rows.Next()
	r.nextMu.Unlock()
	if next {
		return true
	}
	// database/sql 会在最终 EOF 或迭代出错时自动关闭 Rows，关闭后 Columns 返回错误。
	if r.tx != nil || r.cancel != nil {
		if _, err := r.Rows.Columns(); err != nil {
			r.release()
		}
	}
	return false
}

// NextResultSet 切换结果集，列数、列名和扫描类型必须随新结果集重新获取。
func (r *EnhanceRows) NextResultSet() bool {
	if !r.Rows.NextResultSet() {
		r.release()
		return false
	}
	r.columnMetaSlice = nil
	r.scanDest = nil
	return true
}

// SetCancelFunc 在交付游标前绑定库创建的超时上下文。事务切换层级时也会关闭游标。
func (r *EnhanceRows) SetCancelFunc(cancel context.CancelFunc) {
	// database/sql 可能在 Close 之后才观察到内部取消，先保留真正的迭代错误。
	r.cancel = func() {
		r.nextMu.Lock()
		defer r.nextMu.Unlock()
		if r.errAtClose == nil {
			err := r.Rows.Err()
			r.errAtClose = &err
			cancel()
		}
	}
	if r.tx != nil {
		r.tx.mu.Lock()
		_, open := r.tx.openRows[r.Rows]
		if open {
			r.tx.openRows[r.Rows] = r.cancel
		}
		r.tx.mu.Unlock()
		if !open {
			r.cancel()
		}
	}
}
