package account

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"

	liberror "github.com/tqtrungse/payment/internal/platform/error"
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
		return account.Info{}, liberror.ErrNotFound
	}
	if errors.Is(err, sql.ErrNoRows) {
		err = liberror.ErrNotFound
	}
	return account.Info{}, err
}
