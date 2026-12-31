package account

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
)

type GetUsecase struct {
	accReader AccReader
}

func NewGetUsecase(accReader AccReader) *GetUsecase {
	return &GetUsecase{
		accReader: accReader,
	}
}

func (p *GetUsecase) Get(ctx context.Context, id uuid.UUID) (account.Info, error) {
	accounts, err := p.accReader.BatchGetAccounts(ctx, []uuid.UUID{id})
	if err == nil {
		if acc, ok := accounts[id]; ok {
			return acc, nil
		}
		return account.Info{}, ErrAccountNotFound
	}
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrAccountNotFound
	}
	return account.Info{}, err
}
