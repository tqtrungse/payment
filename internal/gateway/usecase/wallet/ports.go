package wallet

import (
	"context"

	"github.com/google/uuid"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
)

type CreateWalletParams struct {
	Currency string
}

type GetWalletParams struct {
	ID uuid.UUID
}

type GetBalanceParams struct {
	ID uuid.UUID
}

type WalletWriter interface {
	CreateWallet(ctx context.Context, params CreateWalletParams) (uuid.UUID, error)
}

type WalletReader interface {
	GetWallet(ctx context.Context, params GetWalletParams) (domainwallet.Info, error)
}

type WalletBalanceReader interface {
	GetBalance(ctx context.Context, params GetBalanceParams) (domainwallet.Balance, error)
}
