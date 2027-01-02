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
	ErrConfigLoaderNil      = errors.New("config loader is nil")
	ErrLoggerNil            = errors.New("logger is nil")
	ErrIdInvalid            = errors.New("invalid id")
	ErrGrpcInterceptorsNil  = errors.New("gRPC: interceptors nil")
	ErrGrpcListenerNil      = errors.New("gRPC: listener must not be nil")
	ErrGrpcFuncRegisterNil  = errors.New("gRPC: funcRegister must not be nil")
)
