package sqlen

import (
	"context"
	"database/sql"
	"errors"
	"sync"
)

var _ EnhancedDbExer = (*TxEnhance)(nil)

// TxEnhance 是对原生 sql.Tx 的包装，除了原本的方法外，另外实现了 EnhancedDbExer 接口定义的额外方法。
type TxEnhance struct {
	*sql.Tx
	dbEnhance *DbEnhance // 用于统一不同驱动在 Go 中的映射类型。
	mu        sync.Mutex
	openRows  map[*sql.Rows]context.CancelFunc
}

func NewTxEnhance(tx *sql.Tx, dbEnhance *DbEnhance) *TxEnhance {
	return &TxEnhance{Tx: tx, dbEnhance: dbEnhance}
}

// EnhancedQueryRow executes a query that is expected to return at most one row.
// 返回增强后的 EnhanceRow 对象，相比原生 sql.Row 提供了更强的数据读取能力。
func (tx *TxEnhance) EnhancedQueryRow(query string, args ...any) *EnhanceRow {
	return tx.EnhancedQueryRowContext(context.Background(), query, args...)
}

// EnhancedQueryRowContext executes a query that is expected to return at most one row.
// 返回增强后的EnhanceRow对象，相比原生sql.Row提供了更强的数据读取能力。
func (tx *TxEnhance) EnhancedQueryRowContext(ctx context.Context, query string, args ...any) *EnhanceRow {
	rows, err := tx.EnhancedQueryContext(ctx, query, args...)
	return &EnhanceRow{rows: rows, err: err}
}

// EnhancedQuery executes a query that returns rows.
// 返回增强后的 EnhanceRows 对象，相比原生 sql.Rows 提供了更强的数据读取能力。
func (tx *TxEnhance) EnhancedQuery(query string, args ...any) (*EnhanceRows, error) {
	return tx.EnhancedQueryContext(context.Background(), query, args...)
}

// EnhancedQueryContext executes a query that returns rows.
// 返回增强后的 EnhanceRows 对象，相比原生 sql.Rows 提供了更强的数据读取能力。
func (tx *TxEnhance) EnhancedQueryContext(ctx context.Context, query string, args ...any) (*EnhanceRows, error) {
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	tx.mu.Lock()
	if tx.openRows == nil {
		tx.openRows = make(map[*sql.Rows]context.CancelFunc)
	}
	tx.openRows[rows] = nil
	tx.mu.Unlock()
	return &EnhanceRows{
		tx:            tx,
		Rows:          rows,
		getScanTypeFn: tx.dbEnhance.getScanTypeFn,
		unifyDataType: tx.dbEnhance.unifyDataType,
	}, nil
}

// CloseRows 在保存点切换之前同步关闭当前事务的游标。
// 有些驱动直到首次 Next 才真正执行 SQL，不能让这些语句在另一层事务中执行。
func (tx *TxEnhance) CloseRows() error {
	tx.mu.Lock()
	rows := tx.openRows
	tx.openRows = nil
	tx.mu.Unlock()

	var err error
	for r, cancel := range rows {
		if closeErr := r.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
		if cancel != nil {
			cancel()
		}
	}
	return err
}
