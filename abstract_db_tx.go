package sqlmer

import (
	"database/sql"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/bunnier/sqlmer/sqlen"
)

var _ TransactionKeeper = (*abstractTransactionKeeper)(nil)

type abstractTransactionKeeper struct {
	*AbstractDbClient
}

// 同一事务的各层共享连接。切换保存点时，不能有其他层同时发送 SQL。
type transactionState struct {
	mu     sync.RWMutex
	tx     *sqlen.TxEnhance
	conn   *sql.Conn // 由最外层事务归还连接池。
	active *transactionScope
	prefix uint32
	nextID uint64
}

// 每次创建嵌套事务都返回独立的作用域，已结束的句柄不能继续使用父事务。
type transactionScope struct {
	*transactionState
	parent    *transactionScope
	savepoint string
	done      bool
}

func newTransactionScope(tx *sqlen.TxEnhance, conn *sql.Conn) *transactionScope {
	root := &transactionScope{transactionState: &transactionState{tx: tx, conn: conn, prefix: rand.Uint32()}}
	root.active = root
	return root
}

// 调用方持有 mu 的读锁或写锁。
func (s *transactionScope) checkActive() error {
	if s.done {
		return fmt.Errorf("%w: transaction has already completed", ErrTran)
	}
	if s.active != s {
		return fmt.Errorf("%w: nested transaction is still active", ErrTran)
	}
	return nil
}

// 保存点命令在原始事务上执行，驱动无需提供受影响的行数。
func (t *abstractTransactionKeeper) execSavepoint(command, name string) error {
	ctx, cancel := t.getExecTimeoutContext()
	defer cancel()
	if _, err := t.scope.tx.ExecContext(ctx, command+" "+name); err != nil {
		return fmt.Errorf("%w: %s: %w", ErrTran, command, err)
	}
	return nil
}

func (t *abstractTransactionKeeper) CreateTransaction() (TransactionKeeper, error) {
	s := t.scope
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkActive(); err != nil {
		return nil, err
	}

	if err := s.tx.CloseRows(); err != nil {
		return nil, fmt.Errorf("%w: close rows before savepoint: %w", ErrTran, err)
	}
	s.nextID++
	// 同一事务内用序号保证唯一，随机前缀避免和调用方手写的保存点重名。
	// 最长 7 + 8 + 1 + 16 = 32 个字符，兼容 SQL Server。
	name := fmt.Sprintf("sqlmer_%08x_%x", s.prefix, s.nextID)
	command := "SAVEPOINT"
	if t.config.Driver == "sqlserver" {
		command = "SAVE TRANSACTION"
	}
	if err := t.execSavepoint(command, name); err != nil {
		return nil, err
	}

	child := *t.AbstractDbClient
	child.scope = &transactionScope{transactionState: s.transactionState, parent: s, savepoint: name}
	s.active = child.scope
	return &abstractTransactionKeeper{&child}, nil
}

// Commit 结束当前层，只有最外层真正提交数据库事务。
func (t *abstractTransactionKeeper) Commit() error {
	s := t.scope
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.checkActive(); err != nil {
		return err
	}
	if err := s.tx.CloseRows(); err != nil {
		return fmt.Errorf("%w: close rows before commit: %w", ErrTran, err)
	}
	if s.parent == nil {
		s.done = true
		defer s.conn.Close()
		return s.tx.Commit()
	}

	// SQL Server 没有释放保存点的命令，保存点随外层事务结束而清理。
	if t.config.Driver != "sqlserver" {
		if err := t.execSavepoint("RELEASE SAVEPOINT", s.savepoint); err != nil {
			return err
		}
	}
	s.done = true
	s.active = s.parent
	return nil
}

func (t *abstractTransactionKeeper) Rollback() error {
	s := t.scope
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done {
		return fmt.Errorf("%w: transaction has already completed", ErrTran)
	}
	return t.rollback()
}

// Close 对已结束的句柄无操作，未提交的层自动回滚。
func (t *abstractTransactionKeeper) Close() error {
	s := t.scope
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.done {
		return nil
	}
	return t.rollback()
}

// rollback 在持有写锁时回滚当前层及其尚未关闭的子层。
func (t *abstractTransactionKeeper) rollback() error {
	s := t.scope
	closeErr := s.tx.CloseRows()
	if s.parent != nil {
		if t.config.Driver == "sqlserver" {
			if err := t.execSavepoint("ROLLBACK TRANSACTION", s.savepoint); err != nil {
				return errors.Join(err, closeErr)
			}
		} else {
			if err := t.execSavepoint("ROLLBACK TO SAVEPOINT", s.savepoint); err != nil {
				return errors.Join(err, closeErr)
			}
			if err := t.execSavepoint("RELEASE SAVEPOINT", s.savepoint); err != nil {
				return errors.Join(err, closeErr)
			}
		}
	}
	for s.active != s.parent {
		s.active.done = true
		s.active = s.active.parent
	}
	if s.parent == nil {
		defer s.conn.Close()
		return errors.Join(s.tx.Rollback(), closeErr)
	}
	return closeErr
}
