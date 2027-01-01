package account

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/domain/account"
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
// It maps sql.ErrNoRows to liberror.ErrNotFound.
func (p *GetAccountBalanceUsecase) Get(ctx context.Context, id uuid.UUID) (account.Balance, error) {
	result, err := p.accReader.GetAccountBalance(ctx, id)
	if err == nil {
		return result, nil
	}
	if errors.Is(err, sql.ErrNoRows) {
		err = liberr.ErrNotFound
	}
	return account.Balance{}, err
}
