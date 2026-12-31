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

type AccCreator interface {
	Create(ctx context.Context, in *CreateAccountParams) (uuid.UUID, error)
}

type AccBalanceGetter interface {
	Get(ctx context.Context, id uuid.UUID) (account.Balance, error)
}
