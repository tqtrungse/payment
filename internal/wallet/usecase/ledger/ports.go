package ledger

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
)

type CreateIdempotencyRecordParams struct {
	SenderAccountID uuid.UUID
	IdempotencyKey  uuid.UUID
	Fingerprint     []byte
}

type CompleteIdempotencyRecordParams struct {
	SenderAccountID uuid.UUID
	IdempotencyKey  uuid.UUID
	TransactionID   transaction.ID
}

type GetIdempotencyRecordParams struct {
	SenderAccountID uuid.UUID
	IdempotencyKey  uuid.UUID
}

type GetIdempotencyRecord struct {
	Fingerprint   []byte
	TransactionID *transaction.ID
}

type IdempotencyRecordWriter interface {
	CreateIdempotencyRecord(txCtx context.Context, params CreateIdempotencyRecordParams) (bool, error)
	CompleteIdempotencyRecord(txCtx context.Context, params CompleteIdempotencyRecordParams) error
}

type IdempotencyRecordReader interface {
	GetIdempotencyRecord(txCtx context.Context, params GetIdempotencyRecordParams) (GetIdempotencyRecord, error)
}

type CreateTransactionRecordParams struct {
	Description string
}

type TransactionWriter interface {
	CreateTransaction(txCtx context.Context, params CreateTransactionRecordParams) (transaction.ID, time.Time, error)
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
	CreateEntry(txCtx context.Context, arg CreateEntryParams) (transaction.EntryID, error)
}

type AccountReader interface {
	BatchGetAccounts(txCtx context.Context, ids []uuid.UUID) (map[uuid.UUID]account.Info, error)
}

// TxManager runs fn inside one database transaction. The context given to fn
// carries the transaction and must be passed to every query that belongs to it.
type TxManager interface {
	Transaction(ctx context.Context, fn func(txCtx context.Context) error) error
}
