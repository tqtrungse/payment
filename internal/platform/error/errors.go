package error

import "errors"

var (
	ErrInternal                 = errors.New("internal error")
	ErrNotFound                 = errors.New("not found error")
	ErrDuplicateKey             = errors.New("duplicate key error")
	ErrIdempotencyKeyReuse      = errors.New("reuse idempotency key")
	ErrTransactionExpired       = errors.New("transaction expired")
	ErrTransactionProcess       = errors.New("transaction process error")
	ErrNormalBalanceInvalid     = errors.New("invalid account normal balance")
	ErrConfigLoaderRequired     = errors.New("config loader is required")
	ErrLoggerRequired           = errors.New("logger is required")
	ErrUuidInvalid              = errors.New("UUID must be a canonical UUIDv7")
	ErrCurrencyInvalid          = errors.New("currency must be a 3-letter uppercase ISO 4217 code")
	ErrHttpEncode               = errors.New("encode HTTP response error")
	ErrHttpRouteRequired        = errors.New("HTTP route is required")
	ErrGrpcInterceptorsRequired = errors.New("gRPC: interceptors is required")
	ErrGrpcListenerRequired     = errors.New("gRPC: listener is required")
	ErrGrpcFuncRegisterRequired = errors.New("gRPC: funcRegister is required")
)
