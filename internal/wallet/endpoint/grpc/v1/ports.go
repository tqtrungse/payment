package v1

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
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

//easyjson:json
type CreateTransactionParams struct {
	IdempotenceKey    uuid.UUID `json:"-"`
	SenderAccountID   uuid.UUID `json:"sender_account_id;omitempty"`
	ReceiverAccountID uuid.UUID `json:"receiver_account_id;omitempty"`
	Description       string    `json:"description;omitempty"`
	Amount            int64     `json:"amount;omitempty"`
	Currency          string    `json:"currency;omitempty"`
}

type TransactionCreator interface {
	Create(ctx context.Context, in CreateTransactionParams) (transaction.ID, error)
}
