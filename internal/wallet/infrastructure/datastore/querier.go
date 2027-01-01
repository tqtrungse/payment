package datastore

import (
	"context"

	libsql "github.com/tqtrungse/payment/internal/platform/database/sql"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore/sqlgen"
)

type Querier struct {
	queries *sqlgen.Queries
}

func NewQuerier(db sqlgen.DBTX) *Querier {
	return &Querier{sqlgen.New(db)}
}

// queriesFor returns the transaction-scoped queries when ctx carries a
// transaction created by libsql.Transaction, otherwise the pool-backed queries.
func (p *Querier) queriesFor(ctx context.Context) *sqlgen.Queries {
	if tx, ok := libsql.TxFromContext(ctx); ok {
		return p.queries.WithTx(tx)
	}
	return p.queries
}
