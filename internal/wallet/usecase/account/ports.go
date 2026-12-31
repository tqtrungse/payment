package account

import (
	"context"
	"time"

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

type UpdateAccountPreAmountParams struct {
	ID        uuid.UUID
	PreAmount int64
	UpdatedAt time.Time
}

type GetAccountBalanceResponse struct {
	Id       uuid.UUID
	Name     string
	Currency string
	Balance  int64
}

type AccWriter interface {
	CreateAccount(ctx context.Context, arg *CreateAccountParams) (uuid.UUID, error)
}

type AccReader interface {
	BatchGetAccounts(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]account.Info, error)
	ListAccountsByOwner(ctx context.Context, ownerID uuid.UUID) ([]account.Info, error)
	GetAccountBalance(ctx context.Context, id uuid.UUID) (GetAccountBalanceResponse, error)
}
