package account

import (
	"context"

	"github.com/google/uuid"

	liberror "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
)

type getUsecase struct {
	accReader AccReader
}

func NewGetUsecase(accReader AccReader) port.AccountGetter {
	return &getUsecase{
		accReader: accReader,
	}
}

func (p *getUsecase) Get(ctx context.Context, id uuid.UUID) (account.Info, error) {
	accounts, err := p.accReader.BatchGetAccounts(ctx, []uuid.UUID{id})
	if err != nil {
		return account.Info{}, err
	}

	acc, ok := accounts[id]
	if !ok {
		return account.Info{}, liberror.ErrNotFound
	}
	return acc, nil
}
