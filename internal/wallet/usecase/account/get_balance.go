package account

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
)

type GetAccountBalanceUsecase struct {
	accReader AccReader
}

func NewGetAccountBalanceUsecase(accReader AccReader) *GetAccountBalanceUsecase {
	return &GetAccountBalanceUsecase{
		accReader: accReader,
	}
}

// Get returns the balance of one account, including every entry created before
// 00:00 UTC on the first day of the next month.
// It maps sql.ErrNoRows to ErrAccountNotFound.
func (p *GetAccountBalanceUsecase) Get(ctx context.Context, id uuid.UUID) (GetAccountBalanceResponse, error) {
	result, err := p.accReader.GetAccountBalance(ctx, id)
	if err == nil {
		return result, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrAccountNotFound
	}
	return GetAccountBalanceResponse{}, err
}
