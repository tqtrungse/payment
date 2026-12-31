package ledger

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
)

type CreateTransactionParams struct {
	Description string
}

type TransactionWriter interface {
	CreateTransaction(ctx context.Context, params CreateTransactionParams) (transaction.ID, time.Time, error)
}

type CreateEntryParams struct {
	TransactionID transaction.ID
	AccountID     uuid.UUID
	Direction     direction.Type
	Amount        int64
	Currency      string
	CreatedAt     time.Time
}

type EntryWriter interface {
	CreateEntry(ctx context.Context, params CreateEntryParams) (transaction.EntryID, error)
}

type AccountReader interface {
	BatchGetAccounts(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]account.Info, error)
}
