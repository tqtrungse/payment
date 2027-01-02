package account

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
)

// CreateAccountParams is the input of the AccWriter port. It is the same type
// as the inbound request until the two need to diverge.
type CreateAccountParams = port.CreateAccountRequest

type AccWriter interface {
	CreateAccount(txCtx context.Context, arg CreateAccountParams) (uuid.UUID, error)
}

type AccReader interface {
	BatchGetAccounts(txCtx context.Context, ids []uuid.UUID) (map[uuid.UUID]account.Info, error)
	GetAccountBalance(txCtx context.Context, id uuid.UUID) (account.Balance, error)
}
