package wallet_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
	infrawallet "github.com/tqtrungse/payment/internal/gateway/infrastructure/wallet"
	usecasewallet "github.com/tqtrungse/payment/internal/gateway/usecase/wallet"
	walletv1 "github.com/tqtrungse/payment/proto/wallet/v1"
)

type walletServiceStub struct {
	createWallet func(ctx context.Context, in *walletv1.CreateWalletRequest) (*walletv1.CreateWalletResponse, error)
	getWallet    func(ctx context.Context, in *walletv1.GetWalletRequest) (*walletv1.GetWalletResponse, error)
	getBalance   func(ctx context.Context, in *walletv1.GetBalanceRequest) (*walletv1.GetBalanceResponse, error)
}

func (s walletServiceStub) CreateWallet(
	ctx context.Context,
	in *walletv1.CreateWalletRequest,
	_ ...grpc.CallOption,
) (*walletv1.CreateWalletResponse, error) {
	return s.createWallet(ctx, in)
}

func (s walletServiceStub) GetWallet(
	ctx context.Context,
	in *walletv1.GetWalletRequest,
	_ ...grpc.CallOption,
) (*walletv1.GetWalletResponse, error) {
	return s.getWallet(ctx, in)
}

func (s walletServiceStub) GetBalance(
	ctx context.Context,
	in *walletv1.GetBalanceRequest,
	_ ...grpc.CallOption,
) (*walletv1.GetBalanceResponse, error) {
	return s.getBalance(ctx, in)
}

func TestClient_CreateWallet(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse("0190a5a0-0000-7000-8000-000000000001")

	t.Run("sends currency and returns wallet ID", func(t *testing.T) {
		t.Parallel()

		var gotReq *walletv1.CreateWalletRequest
		client := infrawallet.NewClient(walletServiceStub{
			createWallet: func(_ context.Context, in *walletv1.CreateWalletRequest) (*walletv1.CreateWalletResponse, error) {
				gotReq = in
				return &walletv1.CreateWalletResponse{Id: walletID.String()}, nil
			},
		})

		got, err := client.CreateWallet(t.Context(), usecasewallet.CreateWalletParams{Currency: "USD"})
		require.NoError(t, err)
		require.Equal(t, walletID, got)
		require.Equal(t, "USD", gotReq.GetCurrency())
	})

	t.Run("returns gRPC error", func(t *testing.T) {
		t.Parallel()

		grpcErr := status.Error(codes.AlreadyExists, "duplicate key error")
		client := infrawallet.NewClient(walletServiceStub{
			createWallet: func(context.Context, *walletv1.CreateWalletRequest) (*walletv1.CreateWalletResponse, error) {
				return nil, grpcErr
			},
		})

		_, err := client.CreateWallet(t.Context(), usecasewallet.CreateWalletParams{Currency: "USD"})
		require.ErrorIs(t, err, grpcErr)
		require.Equal(t, codes.AlreadyExists, status.Code(err))
	})

	t.Run("rejects malformed wallet ID", func(t *testing.T) {
		t.Parallel()

		client := infrawallet.NewClient(walletServiceStub{
			createWallet: func(context.Context, *walletv1.CreateWalletRequest) (*walletv1.CreateWalletResponse, error) {
				return &walletv1.CreateWalletResponse{Id: "not-a-uuid"}, nil
			},
		})

		_, err := client.CreateWallet(t.Context(), usecasewallet.CreateWalletParams{Currency: "USD"})
		require.ErrorContains(t, err, "parse wallet id")
	})
}

func TestClient_GetWallet(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse("0190a5a0-0000-7000-8000-000000000001")
	createdAt := time.Date(2026, time.December, 26, 10, 0, 0, 0, time.UTC)

	t.Run("maps the proto wallet to the domain wallet", func(t *testing.T) {
		t.Parallel()

		var gotReq *walletv1.GetWalletRequest
		client := infrawallet.NewClient(walletServiceStub{
			getWallet: func(_ context.Context, in *walletv1.GetWalletRequest) (*walletv1.GetWalletResponse, error) {
				gotReq = in
				return &walletv1.GetWalletResponse{
					Wallet: &walletv1.Wallet{
						Id:        walletID.String(),
						OwnerId:   "owner-1",
						Currency:  "USD",
						CreatedAt: timestamppb.New(createdAt),
					},
				}, nil
			},
		})

		got, err := client.GetWallet(t.Context(), usecasewallet.GetWalletParams{ID: walletID})
		require.NoError(t, err)
		require.Equal(t, walletID.String(), gotReq.GetWalletId())
		require.Equal(t, domainwallet.Info{
			ID:        walletID,
			OwnerID:   "owner-1",
			Currency:  "USD",
			CreatedAt: createdAt,
		}, got)
	})

	t.Run("returns gRPC error", func(t *testing.T) {
		t.Parallel()

		grpcErr := status.Error(codes.NotFound, "not found error")
		client := infrawallet.NewClient(walletServiceStub{
			getWallet: func(context.Context, *walletv1.GetWalletRequest) (*walletv1.GetWalletResponse, error) {
				return nil, grpcErr
			},
		})

		_, err := client.GetWallet(t.Context(), usecasewallet.GetWalletParams{ID: walletID})
		require.ErrorIs(t, err, grpcErr)
	})

	t.Run("rejects malformed wallet ID", func(t *testing.T) {
		t.Parallel()

		client := infrawallet.NewClient(walletServiceStub{
			getWallet: func(context.Context, *walletv1.GetWalletRequest) (*walletv1.GetWalletResponse, error) {
				return &walletv1.GetWalletResponse{Wallet: &walletv1.Wallet{Id: "not-a-uuid"}}, nil
			},
		})

		_, err := client.GetWallet(t.Context(), usecasewallet.GetWalletParams{ID: walletID})
		require.ErrorContains(t, err, "parse wallet id")
	})
}

func TestClient_GetBalance(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse("0190a5a0-0000-7000-8000-000000000001")

	t.Run("maps the proto balance to the domain balance", func(t *testing.T) {
		t.Parallel()

		var gotReq *walletv1.GetBalanceRequest
		client := infrawallet.NewClient(walletServiceStub{
			getBalance: func(_ context.Context, in *walletv1.GetBalanceRequest) (*walletv1.GetBalanceResponse, error) {
				gotReq = in
				return &walletv1.GetBalanceResponse{
					WalletId: walletID.String(),
					Balance: &walletv1.Money{
						AmountMinor: 1050,
						Currency:    "USD",
					},
				}, nil
			},
		})

		got, err := client.GetBalance(t.Context(), usecasewallet.GetBalanceParams{ID: walletID})
		require.NoError(t, err)
		require.Equal(t, walletID.String(), gotReq.GetWalletId())
		require.Equal(t, domainwallet.Balance{
			WalletID:    walletID,
			AmountMinor: 1050,
			Currency:    "USD",
		}, got)
	})

	t.Run("returns gRPC error", func(t *testing.T) {
		t.Parallel()

		grpcErr := status.Error(codes.NotFound, "not found error")
		client := infrawallet.NewClient(walletServiceStub{
			getBalance: func(context.Context, *walletv1.GetBalanceRequest) (*walletv1.GetBalanceResponse, error) {
				return nil, grpcErr
			},
		})

		_, err := client.GetBalance(t.Context(), usecasewallet.GetBalanceParams{ID: walletID})
		require.ErrorIs(t, err, grpcErr)
	})
}
