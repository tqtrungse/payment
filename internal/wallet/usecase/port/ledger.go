package port

import (
	"context"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
)

type CreateTransactionRequest struct {
	IdempotencyKey    uuid.UUID
	SenderAccountID   uuid.UUID
	ReceiverAccountID uuid.UUID
	Description       string
	Amount            int64
	Currency          string
}

type TransactionCreator interface {
	Create(ctx context.Context, req CreateTransactionRequest) (transaction.ID, error)
}
