package wallet

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/gateway/usecase/port"
)

type createUsecase struct {
	walletWriter WalletWriter
}

func NewCreateUsecase(walletWriter WalletWriter) port.WalletCreator {
	return &createUsecase{
		walletWriter: walletWriter,
	}
}

func (p *createUsecase) Create(ctx context.Context, req port.CreateWalletRequest) (uuid.UUID, error) {
	return p.walletWriter.CreateWallet(ctx, CreateWalletParams{
		Currency: req.Currency,
	})
}
