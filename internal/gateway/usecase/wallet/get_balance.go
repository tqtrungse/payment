package wallet

import (
	"context"

	"github.com/google/uuid"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
	"github.com/tqtrungse/payment/internal/gateway/usecase/port"
)

type getBalanceUsecase struct {
	walletBalanceReader WalletBalanceReader
}

func NewGetBalanceUsecase(walletBalanceReader WalletBalanceReader) port.WalletBalanceGetter {
	return &getBalanceUsecase{
		walletBalanceReader: walletBalanceReader,
	}
}

func (p *getBalanceUsecase) Get(ctx context.Context, id uuid.UUID) (domainwallet.Balance, error) {
	return p.walletBalanceReader.GetBalance(ctx, GetBalanceParams{
		ID: id,
	})
}
