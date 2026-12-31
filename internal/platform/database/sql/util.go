package sql

import (
	"context"
	"database/sql"
	"errors"
	"log"
)

type txContextKey struct{}

// Transaction begins a transaction and stores it in the context passed to fn.
// It commits when fn returns nil and rolls back otherwise. Callers that run
// queries inside fn should obtain the transaction with TxFromContext.
func Transaction(ctx context.Context, db *sql.DB, fn func(ctx context.Context) error) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer func() {
		r := recover()
		if r == nil {
			return
		}
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			log.Printf("transaction.rollback error: %s", rollbackErr.Error())
		}
		panic(r)
	}()

	err = fn(context.WithValue(ctx, txContextKey{}, tx))
	if err != nil {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && !errors.Is(rollbackErr, sql.ErrTxDone) {
			log.Printf("transaction.rollback error: %s", rollbackErr.Error())
		}
		return err
	}

	if commitErr := tx.Commit(); commitErr != nil {
		log.Printf("transaction.commit error: %s", commitErr.Error())
		return commitErr
	}
	return nil
}

// TxFromContext returns the transaction stored in ctx by Transaction.
func TxFromContext(ctx context.Context) (*sql.Tx, bool) {
	tx, ok := ctx.Value(txContextKey{}).(*sql.Tx)
	return tx, ok
}
