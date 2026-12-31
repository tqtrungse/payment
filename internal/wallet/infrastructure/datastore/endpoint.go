package datastore

import (
	"context"

	libsql "github.com/tqtrungse/payment/internal/platform/database/sql"
)

type Endpoint struct {
	queries *Queries
}

func NewEndpoint(db DBTX) *Endpoint {
	return &Endpoint{New(db)}
}

// queriesFor returns the transaction-scoped queries when ctx carries a
// transaction created by libsql.Transaction, otherwise the pool-backed queries.
func (p *Endpoint) queriesFor(ctx context.Context) *Queries {
	if tx, ok := libsql.TxFromContext(ctx); ok {
		return p.queries.WithTx(tx)
	}
	return p.queries
}
