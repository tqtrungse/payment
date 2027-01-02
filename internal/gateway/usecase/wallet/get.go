package wallet

import (
	"context"

	"github.com/google/uuid"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
	"github.com/tqtrungse/payment/internal/gateway/usecase/port"
)

type getUsecase struct {
	walletReader WalletReader
}

func NewGetUsecase(walletReader WalletReader) port.WalletGetter {
	return &getUsecase{
		walletReader: walletReader,
	}
}

func (p *getUsecase) Get(ctx context.Context, id uuid.UUID) (domainwallet.Info, error) {
	return p.walletReader.GetWallet(ctx, GetWalletParams{
		ID: id,
	})
}
