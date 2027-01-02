package port

import (
	"context"

	"github.com/google/uuid"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
)

type CreateWalletRequest struct {
	Currency string
}

type WalletCreator interface {
	Create(ctx context.Context, req CreateWalletRequest) (uuid.UUID, error)
}

type WalletGetter interface {
	Get(ctx context.Context, id uuid.UUID) (domainwallet.Info, error)
}

type WalletBalanceGetter interface {
	Get(ctx context.Context, id uuid.UUID) (domainwallet.Balance, error)
}
