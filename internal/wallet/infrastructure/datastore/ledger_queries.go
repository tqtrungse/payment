package datastore

import (
	"context"
	"time"

	libsql "github.com/tqtrungse/payment/internal/platform/database/sql"
	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore/sqlgen"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore/transform"
	usecaseledger "github.com/tqtrungse/payment/internal/wallet/usecase/ledger"
)

func (p *Querier) CreateTransaction(ctx context.Context, arg usecaseledger.CreateTransactionRecordParams) (transaction.ID, time.Time, error) {
	row, err := p.queriesFor(ctx).CreateTransaction(ctx, arg.Description)
	if err == nil {
		return transaction.ID(row.ID), row.CreatedAt, nil
	}
	if violation, _, ok := libsql.ParseViolationError(err); ok && violation == libsql.Violations.Unique {
		err = liberr.ErrDuplicateKey
	}
	return 0, time.Time{}, err
}

func (p *Querier) CreateEntry(ctx context.Context, arg usecaseledger.CreateEntryParams) (transaction.EntryID, error) {
	direction, err := transform.ToEntryDirection(arg.Direction)
	if err != nil {
		return 0, err
	}

	id, err := p.queriesFor(ctx).CreateEntry(
		ctx,
		sqlgen.CreateEntryParams{
			TransactionID: arg.TransactionID.Int64(),
			AccountID:     arg.AccountID,
			Direction:     direction,
			Amount:        arg.Amount,
			Currency:      arg.Currency,
			CreatedAt:     arg.CreatedAt,
		},
	)
	if err == nil {
		return transaction.EntryID(id), nil
	}
	if violation, _, ok := libsql.ParseViolationError(err); ok && violation == libsql.Violations.Unique {
		err = liberr.ErrDuplicateKey
	}
	return 0, err
}
