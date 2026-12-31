package datastore

import (
	"context"
	"time"

	"github.com/tqtrungse/payment/internal/platform/database/sql"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
	ledgerusecase "github.com/tqtrungse/payment/internal/wallet/usecase/ledger"
)

func (p *Endpoint) CreateTransaction(ctx context.Context, params ledgerusecase.CreateTransactionParams) (transaction.ID, time.Time, error) {
	row, err := p.queriesFor(ctx).CreateTransaction(ctx, params.Description)
	if err == nil {
		return transaction.ID(row.ID), row.CreatedAt, nil
	}

	if violation, _, ok := sql.ParseViolationError(err); ok && violation == sql.Violations.Unique {
		err = ledgerusecase.ErrTransactionDuplicatedPrimaryKey
	}
	return 0, time.Time{}, err
}

func (p *Endpoint) CreateEntry(ctx context.Context, params ledgerusecase.CreateEntryParams) (transaction.EntryID, error) {
	direction, err := toEntryDirection(params.Direction)
	if err != nil {
		return 0, err
	}

	id, err := p.queriesFor(ctx).CreateEntry(
		ctx,
		CreateEntryParams{
			TransactionID: params.TransactionID.Int64(),
			AccountID:     params.AccountID,
			Direction:     direction,
			Amount:        params.Amount,
			Currency:      params.Currency,
			CreatedAt:     params.CreatedAt,
		},
	)
	if err == nil {
		return transaction.EntryID(id), nil
	}

	if violation, _, ok := sql.ParseViolationError(err); ok && violation == sql.Violations.Unique {
		err = ledgerusecase.ErrEntryDuplicatedPrimaryKey
	}
	return 0, err
}
