package transform_test

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/timestamppb"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
	"github.com/tqtrungse/payment/internal/gateway/infrastructure/wallet/transform"
	walletv1 "github.com/tqtrungse/payment/proto/wallet/v1"
)

func TestToDomainWallet(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse("0190a5a0-0000-7000-8000-000000000001")
	createdAt := time.Date(2026, time.December, 26, 10, 0, 0, 0, time.UTC)

	t.Run("maps all fields", func(t *testing.T) {
		t.Parallel()

		got, err := transform.ToDomainWallet(&walletv1.Wallet{
			Id:        walletID.String(),
			OwnerId:   "owner-1",
			Currency:  "USD",
			CreatedAt: timestamppb.New(createdAt),
		})
		require.NoError(t, err)
		require.Equal(t, domainwallet.Info{
			ID:        walletID,
			OwnerID:   "owner-1",
			Currency:  "USD",
			CreatedAt: createdAt,
		}, got)
	})

	t.Run("rejects malformed id", func(t *testing.T) {
		t.Parallel()

		_, err := transform.ToDomainWallet(&walletv1.Wallet{Id: "not-a-uuid"})
		require.ErrorContains(t, err, "parse wallet id")
	})
}

func TestToDomainBalance(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse("0190a5a0-0000-7000-8000-000000000001")

	t.Run("maps all fields", func(t *testing.T) {
		t.Parallel()

		got, err := transform.ToDomainBalance(&walletv1.GetBalanceResponse{
			WalletId: walletID.String(),
			Balance: &walletv1.Money{
				AmountMinor: 1050,
				Currency:    "USD",
			},
		})
		require.NoError(t, err)
		require.Equal(t, domainwallet.Balance{
			WalletID:    walletID,
			AmountMinor: 1050,
			Currency:    "USD",
		}, got)
	})

	t.Run("rejects malformed id", func(t *testing.T) {
		t.Parallel()

		_, err := transform.ToDomainBalance(&walletv1.GetBalanceResponse{WalletId: "not-a-uuid"})
		require.ErrorContains(t, err, "parse wallet id")
	})
}
