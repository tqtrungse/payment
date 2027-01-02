package grpc

import (
	"errors"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

// errorStatus maps a domain sentinel error to a gRPC status. It reports false
// when err does not wrap a known sentinel.
func errorStatus(err error) (*status.Status, bool) {
	switch {
	case errors.Is(err, liberr.ErrNotFound):
		return status.New(codes.NotFound, liberr.ErrNotFound.Error()), true

	case errors.Is(err, liberr.ErrDuplicateKey):
		return status.New(codes.AlreadyExists, liberr.ErrDuplicateKey.Error()), true

	case errors.Is(err, liberr.ErrIdempotencyKeyReuse):
		return status.New(codes.FailedPrecondition, liberr.ErrIdempotencyKeyReuse.Error()), true

	case errors.Is(err, liberr.ErrTransactionExpired):
		return status.New(codes.Aborted, liberr.ErrTransactionExpired.Error()), true

	case errors.Is(err, liberr.ErrTransactionProcess):
		return status.New(codes.FailedPrecondition, liberr.ErrTransactionProcess.Error()), true

	case errors.Is(err, liberr.ErrUuidInvalid):
		return status.New(codes.InvalidArgument, liberr.ErrUuidInvalid.Error()), true

	case errors.Is(err, liberr.ErrNormalBalanceInvalid):
		return status.New(codes.InvalidArgument, liberr.ErrNormalBalanceInvalid.Error()), true

	case errors.Is(err, liberr.ErrInternal):
		return status.New(codes.Internal, liberr.ErrInternal.Error()), true
	}
	return nil, false
}

// toStatus converts an error returned by a handler into a gRPC status error.
// A status error is returned unchanged. A known domain error maps to its
// status with the sentinel message, so wrapped details do not reach the
// client. Any other error is logged and reported as codes.Internal.
func toStatus(logger *zap.Logger, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	if st, ok := errorStatus(err); ok {
		return st.Err()
	}

	logger.Error("unhandled gRPC handler error", zap.Error(err))
	return status.Error(codes.Internal, liberr.ErrInternal.Error())
}
