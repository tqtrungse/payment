package datastore

import (
	"context"
	"database/sql"
	"errors"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore/sqlgen"
	usecaseledger "github.com/tqtrungse/payment/internal/wallet/usecase/ledger"
)

func (p *Querier) CreateIdempotencyRecord(ctx context.Context, arg usecaseledger.CreateIdempotencyRecordParams) (bool, error) {
	rowsAffected, err := p.queriesFor(ctx).CreateIdempotencyRecord(ctx, sqlgen.CreateIdempotencyRecordParams{
		SenderAccountID: arg.SenderAccountID,
		IdempotencyKey:  arg.IdempotencyKey,
		Fingerprint:     arg.Fingerprint,
	})
	return rowsAffected == 1, err
}

func (p *Querier) CompleteIdempotencyRecord(ctx context.Context, arg usecaseledger.CompleteIdempotencyRecordParams) error {
	return p.queriesFor(ctx).CompleteIdempotencyRecord(ctx, sqlgen.CompleteIdempotencyRecordParams{
		SenderAccountID: arg.SenderAccountID,
		IdempotencyKey:  arg.IdempotencyKey,
		TransactionID: sql.NullInt64{
			Int64: arg.TransactionID.Int64(),
			Valid: true,
		},
	})
}

func (p *Querier) GetIdempotencyRecord(ctx context.Context, arg usecaseledger.GetIdempotencyRecordParams) (usecaseledger.GetIdempotencyRecord, error) {
	resp, err := p.queriesFor(ctx).GetIdempotencyRecord(ctx, sqlgen.GetIdempotencyRecordParams{
		SenderAccountID: arg.SenderAccountID,
		IdempotencyKey:  arg.IdempotencyKey,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return usecaseledger.GetIdempotencyRecord{}, liberr.ErrNotFound
		}
		return usecaseledger.GetIdempotencyRecord{}, err
	}

	var tranID *transaction.ID
	if resp.TransactionID.Valid {
		tranID = new(transaction.ID)
		*tranID = transaction.ID(resp.TransactionID.Int64)
	}
	return usecaseledger.GetIdempotencyRecord{
		Fingerprint:   resp.Fingerprint,
		TransactionID: tranID,
	}, nil
}
