package port

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
)

type CreateAccountRequest struct {
	OwnerID       *uuid.UUID
	Name          string
	Currency      string
	NormalBalance direction.Type
}

type AccountCreator interface {
	Create(ctx context.Context, in CreateAccountRequest) (uuid.UUID, error)
}

type AccountGetter interface {
	Get(ctx context.Context, id uuid.UUID) (account.Info, error)
}

type AccountBalanceGetter interface {
	Get(ctx context.Context, id uuid.UUID) (account.Balance, error)
}
