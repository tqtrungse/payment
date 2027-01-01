package ledger

import "errors"

var (
	ErrTransactionDuplicatedPrimaryKey = errors.New("duplicate transaction primary key")
	ErrTransactionExpired              = errors.New("transaction expired")
	ErrTransactionProcess              = errors.New("transaction process error")
	ErrEntryDuplicatedPrimaryKey       = errors.New("duplicate entry primary key")
	ErrNormalBalanceInvalid            = errors.New("invalid account normal balance")
	ErrAccountSenderNotFound           = errors.New("sender account not found")
	ErrAccountReceiverNotFound         = errors.New("receiver account not found")
	ErrIdempotencyKeyReuse             = errors.New("reuse idempotency key")
	ErrInternal                        = errors.New("internal error")
)
