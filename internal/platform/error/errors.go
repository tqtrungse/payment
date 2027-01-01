package error

import "errors"

var (
	ErrInternal             = errors.New("internal error")
	ErrNotFound             = errors.New("not found error")
	ErrDuplicateKey         = errors.New("duplicate key error")
	ErrIdempotencyKeyReuse  = errors.New("reuse idempotency key")
	ErrTransactionExpired   = errors.New("transaction expired")
	ErrTransactionProcess   = errors.New("transaction process error")
	ErrNormalBalanceInvalid = errors.New("invalid account normal balance")
)
