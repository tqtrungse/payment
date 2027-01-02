package datastore

import (
	"context"
	"database/sql"

	libsql "github.com/tqtrungse/payment/internal/platform/database/sql"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore/sqlgen"
)

type Querier struct {
	db      *sql.DB
	queries *sqlgen.Queries
}

func NewQuerier(db *sql.DB) *Querier {
	return &Querier{
		db:      db,
		queries: sqlgen.New(db),
	}
}

// Transaction runs fn in one database transaction. The context passed to fn
// carries the transaction, so queriesFor uses it for the queries inside fn.
func (p *Querier) Transaction(ctx context.Context, fn func(txCtx context.Context) error) error {
	return libsql.Transaction(ctx, p.db, fn)
}

// queriesFor returns the transaction-scoped queries when ctx carries a
// transaction created by libsql.Transaction, otherwise the pool-backed queries.
func (p *Querier) queriesFor(ctx context.Context) *sqlgen.Queries {
	if tx, ok := libsql.TxFromContext(ctx); ok {
		return p.queries.WithTx(tx)
	}
	return p.queries
}
