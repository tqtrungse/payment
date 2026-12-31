package ledger

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
)

type CreateTransactionParams struct {
	SenderAccountID   uuid.UUID
	ReceiverAccountID uuid.UUID
	Description       string
	Amount            int64
	Currency          string
}

type TransactionCreator interface {
	Create(ctx context.Context, in CreateTransactionParams) (transaction.ID, error)
}
