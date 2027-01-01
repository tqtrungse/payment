package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
)

type CreateAccountParams struct {
	OwnerID       *uuid.UUID
	Name          string
	Currency      string
	NormalBalance direction.Type
}

type AccWriter interface {
	CreateAccount(txCtx context.Context, arg CreateAccountParams) (uuid.UUID, error)
}

type AccReader interface {
	BatchGetAccounts(txCtx context.Context, ids []uuid.UUID) (map[uuid.UUID]account.Info, error)
	ListAccountsByOwner(txCtx context.Context, ownerID uuid.UUID) ([]account.Info, error)
	GetAccountBalance(txCtx context.Context, id uuid.UUID) (account.Balance, error)
}
