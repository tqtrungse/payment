package grpc

import (
	"errors"
	"fmt"
	"testing"

	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

func TestToStatus_KnownErrors(t *testing.T) {
	t.Parallel()

	logger := zap.NewNop()

	for _, test := range []struct {
		name     string
		err      error
		wantCode codes.Code
		wantMsg  string
	}{
		{
			name:     "not found",
			err:      liberr.ErrNotFound,
			wantCode: codes.NotFound,
			wantMsg:  liberr.ErrNotFound.Error(),
		},
		{
			name:     "wrapped not found does not leak detail",
			err:      fmt.Errorf("%w: account 123", liberr.ErrNotFound),
			wantCode: codes.NotFound,
			wantMsg:  liberr.ErrNotFound.Error(),
		},
		{
			name:     "duplicate key",
			err:      liberr.ErrDuplicateKey,
			wantCode: codes.AlreadyExists,
			wantMsg:  liberr.ErrDuplicateKey.Error(),
		},
		{
			name:     "idempotency key reuse",
			err:      liberr.ErrIdempotencyKeyReuse,
			wantCode: codes.FailedPrecondition,
			wantMsg:  liberr.ErrIdempotencyKeyReuse.Error(),
		},
		{
			name:     "transaction expired",
			err:      liberr.ErrTransactionExpired,
			wantCode: codes.Aborted,
			wantMsg:  liberr.ErrTransactionExpired.Error(),
		},
		{
			name:     "transaction in process",
			err:      liberr.ErrTransactionProcess,
			wantCode: codes.FailedPrecondition,
			wantMsg:  liberr.ErrTransactionProcess.Error(),
		},
		{
			name:     "normal balance invalid",
			err:      liberr.ErrNormalBalanceInvalid,
			wantCode: codes.InvalidArgument,
			wantMsg:  liberr.ErrNormalBalanceInvalid.Error(),
		},
		{
			name:     "id invalid",
			err:      fmt.Errorf("%w: id is not a UUID v7", liberr.ErrUuidInvalid),
			wantCode: codes.InvalidArgument,
			wantMsg:  liberr.ErrUuidInvalid.Error(),
		},
		{
			name:     "internal",
			err:      fmt.Errorf("%w: db down", liberr.ErrInternal),
			wantCode: codes.Internal,
			wantMsg:  liberr.ErrInternal.Error(),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got := toStatus(logger, test.err)

			st, ok := status.FromError(got)
			if !ok {
				t.Fatalf("got non-status error %v", got)
			}
			if st.Code() != test.wantCode {
				t.Errorf("code = %v, want %v", st.Code(), test.wantCode)
			}
			if st.Message() != test.wantMsg {
				t.Errorf("message = %q, want %q", st.Message(), test.wantMsg)
			}
		})
	}
}

func TestToStatus_StatusErrorPassesThrough(t *testing.T) {
	t.Parallel()

	want := status.Error(codes.PermissionDenied, "denied")
	if got := toStatus(zap.NewNop(), want); got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestToStatus_Nil(t *testing.T) {
	t.Parallel()

	if got := toStatus(zap.NewNop(), nil); got != nil {
		t.Fatalf("got %v, want nil", got)
	}
}

func TestToStatus_UnknownError(t *testing.T) {
	t.Parallel()

	got := toStatus(zap.NewNop(), errors.New("connection reset"))

	st, ok := status.FromError(got)
	if !ok {
		t.Fatalf("got non-status error %v", got)
	}
	if st.Code() != codes.Internal {
		t.Errorf("code = %v, want %v", st.Code(), codes.Internal)
	}
	if st.Message() != liberr.ErrInternal.Error() {
		t.Errorf("message = %q, want %q", st.Message(), liberr.ErrInternal.Error())
	}
}
