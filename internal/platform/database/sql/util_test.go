package sql

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

const transactionTestDriverName = "libsql-transaction-test"

type transactionTestContextKey struct{}

type transactionTestState struct {
	beginErr    error
	commitErr   error
	rollbackErr error

	beginCount    int
	commitCount   int
	rollbackCount int
}

type transactionTestDriver struct{}

func (transactionTestDriver) Open(dsn string) (driver.Conn, error) {
	value, exists := transactionTestStates.Load(dsn)
	if !exists {
		return nil, fmt.Errorf("unknown test DSN %q", dsn)
	}
	return &transactionTestConn{
		state: value.(*transactionTestState),
	}, nil
}

type transactionTestConn struct {
	state *transactionTestState
}

func (c *transactionTestConn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("prepare is not supported")
}

func (c *transactionTestConn) Close() error {
	return nil
}

func (c *transactionTestConn) Begin() (driver.Tx, error) {
	return c.BeginTx(context.Background(), driver.TxOptions{})
}

func (c *transactionTestConn) BeginTx(context.Context, driver.TxOptions) (driver.Tx, error) {
	c.state.beginCount++
	if c.state.beginErr != nil {
		return nil, c.state.beginErr
	}
	return &transactionTestTx{
		state: c.state,
	}, nil
}

type transactionTestTx struct {
	state *transactionTestState
}

func (t *transactionTestTx) Commit() error {
	t.state.commitCount++
	return t.state.commitErr
}

func (t *transactionTestTx) Rollback() error {
	t.state.rollbackCount++
	return t.state.rollbackErr
}

var (
	transactionTestStates       sync.Map
	transactionTestDriverSerial atomic.Int64
)

func init() {
	sql.Register(transactionTestDriverName, transactionTestDriver{})
}

func TestTransaction(t *testing.T) {
	errBegin := errors.New("begin failed")
	errCallback := errors.New("callback failed")
	errCommit := errors.New("commit failed")
	errRollback := errors.New("rollback failed")

	testCases := []struct {
		name              string
		state             *transactionTestState
		callback          func(t *testing.T, ctx context.Context) error
		wantErr           error
		wantPanic         any
		wantBeginCount    int
		wantCommitCount   int
		wantRollbackCount int
	}{
		{
			name:  "commits when callback returns nil",
			state: &transactionTestState{},
			callback: func(t *testing.T, ctx context.Context) error {
				tx, exists := TxFromContext(ctx)
				if !exists || tx == nil {
					t.Fatalf("TxFromContext() = (%v, %v), want a non-nil transaction", tx, exists)
				}
				if got := ctx.Value(transactionTestContextKey{}); got != "parent-value" {
					t.Fatalf("ctx.Value() = %v, want %q", got, "parent-value")
				}
				return nil
			},
			wantBeginCount:    1,
			wantCommitCount:   1,
			wantRollbackCount: 0,
		},
		{
			name:  "rolls back when callback returns an error",
			state: &transactionTestState{},
			callback: func(t *testing.T, ctx context.Context) error {
				return errCallback
			},
			wantErr:           errCallback,
			wantBeginCount:    1,
			wantCommitCount:   0,
			wantRollbackCount: 1,
		},
		{
			name: "returns begin error and does not call callback",
			state: &transactionTestState{
				beginErr: errBegin,
			},
			callback: func(t *testing.T, ctx context.Context) error {
				t.Fatal("callback must not run when begin fails")
				return nil
			},
			wantErr:           errBegin,
			wantBeginCount:    1,
			wantCommitCount:   0,
			wantRollbackCount: 0,
		},
		{
			name: "returns commit error",
			state: &transactionTestState{
				commitErr: errCommit,
			},
			callback: func(t *testing.T, ctx context.Context) error {
				return nil
			},
			wantErr:           errCommit,
			wantBeginCount:    1,
			wantCommitCount:   1,
			wantRollbackCount: 0,
		},
		{
			name: "returns callback error when rollback fails",
			state: &transactionTestState{
				rollbackErr: errRollback,
			},
			callback: func(t *testing.T, ctx context.Context) error {
				return errCallback
			},
			wantErr:           errCallback,
			wantBeginCount:    1,
			wantCommitCount:   0,
			wantRollbackCount: 1,
		},
		{
			name:  "rolls back and repanics when callback panics",
			state: &transactionTestState{},
			callback: func(t *testing.T, ctx context.Context) error {
				panic("callback panic")
			},
			wantPanic:         "callback panic",
			wantBeginCount:    1,
			wantCommitCount:   0,
			wantRollbackCount: 1,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			dsn := fmt.Sprintf("transaction-test-%d", transactionTestDriverSerial.Add(1))
			transactionTestStates.Store(dsn, testCase.state)
			t.Cleanup(func() {
				transactionTestStates.Delete(dsn)
			})

			db, err := sql.Open(transactionTestDriverName, dsn)
			if err != nil {
				t.Fatalf("sql.Open() error = %v", err)
			}
			t.Cleanup(func() {
				err := db.Close()
				if err != nil {
					t.Errorf("db.Close() error = %v", err)
				}
			})

			parentCtx := context.WithValue(t.Context(), transactionTestContextKey{}, "parent-value")

			var panicValue any
			func() {
				defer func() {
					panicValue = recover()
				}()
				err = Transaction(parentCtx, db, func(ctx context.Context) error {
					return testCase.callback(t, ctx)
				})
			}()

			if testCase.wantPanic != nil {
				if panicValue != testCase.wantPanic {
					t.Fatalf("panic value = %v, want %v", panicValue, testCase.wantPanic)
				}
			} else if panicValue != nil {
				t.Fatalf("unexpected panic value = %v", panicValue)
			}

			if testCase.wantPanic == nil && !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Transaction() error = %v, want %v", err, testCase.wantErr)
			}
			if testCase.state.beginCount != testCase.wantBeginCount {
				t.Errorf("begin count = %d, want %d", testCase.state.beginCount, testCase.wantBeginCount)
			}
			if testCase.state.commitCount != testCase.wantCommitCount {
				t.Errorf("commit count = %d, want %d", testCase.state.commitCount, testCase.wantCommitCount)
			}
			if testCase.state.rollbackCount != testCase.wantRollbackCount {
				t.Errorf("rollback count = %d, want %d", testCase.state.rollbackCount, testCase.wantRollbackCount)
			}
		})
	}
}
