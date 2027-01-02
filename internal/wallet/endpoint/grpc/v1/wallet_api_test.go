package v1_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	libgrpc "github.com/tqtrungse/payment/internal/platform/grpc"
	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	v1 "github.com/tqtrungse/payment/internal/wallet/endpoint/grpc/v1"
	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
	portmocks "github.com/tqtrungse/payment/internal/wallet/usecase/port/mocks"
	walletv1 "github.com/tqtrungse/payment/proto/wallet/v1"
)

const testWalletID = "0190a5a0-0000-7000-8000-000000000001"

type testMocks struct {
	creator *portmocks.MockAccountCreator
	getter  *portmocks.MockAccountGetter
	balance *portmocks.MockAccountBalanceGetter
}

func newTestServer(t *testing.T) (*v1.Server, testMocks) {
	t.Helper()

	controller := gomock.NewController(t)
	m := testMocks{
		creator: portmocks.NewMockAccountCreator(controller),
		getter:  portmocks.NewMockAccountGetter(controller),
		balance: portmocks.NewMockAccountBalanceGetter(controller),
	}
	server := v1.NewServer(libgrpc.Config{}, zap.NewNop(), m.creator, m.getter, m.balance)
	return server, m
}

func TestCreateWallet(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse(testWalletID)
	errCreate := errors.New("create account failed")

	for _, test := range []struct {
		name       string
		currency   string
		creatorID  uuid.UUID
		creatorErr error
		wantID     string
		wantErr    error
	}{
		{
			name:      "creates a wallet",
			currency:  "USD",
			creatorID: walletID,
			wantID:    testWalletID,
		},
		{
			name:       "returns creator error",
			currency:   "USD",
			creatorID:  uuid.Nil,
			creatorErr: errCreate,
			wantErr:    errCreate,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server, m := newTestServer(t)
			m.creator.
				EXPECT().
				Create(gomock.Any(), port.CreateAccountRequest{
					OwnerID:       nil,
					Name:          test.currency + " wallet",
					Currency:      test.currency,
					NormalBalance: direction.Types.Credit,
				}).
				Return(test.creatorID, test.creatorErr)

			resp, err := server.CreateWallet(t.Context(), &walletv1.CreateWalletRequest{
				Currency: test.currency,
			})
			if test.wantErr != nil {
				require.ErrorIs(t, err, test.wantErr)
				require.Nil(t, resp)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.wantID, resp.GetId())
		})
	}
}

func TestGetWallet(t *testing.T) {
	t.Parallel()

	ownerID := uuid.MustParse("0190a5a0-0000-7000-8000-000000000002")
	walletID := uuid.MustParse(testWalletID)
	createdAt := time.Date(2026, time.December, 26, 10, 0, 0, 0, time.UTC)
	walletInfo := account.Info{
		ID:            walletID,
		OwnerID:       &ownerID,
		Name:          "USD wallet",
		Currency:      "USD",
		NormalBalance: direction.Types.Credit,
		CreatedAt:     createdAt,
	}
	errRead := errors.New("get account failed")

	for _, test := range []struct {
		name       string
		walletID   string
		getterResp account.Info
		getterErr  error
		wantResp   *walletv1.GetWalletResponse
		wantErr    error
		wantCalled bool
	}{
		{
			name:       "returns the wallet",
			walletID:   testWalletID,
			getterResp: walletInfo,
			wantResp: &walletv1.GetWalletResponse{
				Wallet: &walletv1.Wallet{
					Id:        testWalletID,
					OwnerId:   "",
					Currency:  "USD",
					CreatedAt: timestamppb.New(createdAt),
				},
			},
			wantCalled: true,
		},
		{
			name:       "returns getter error",
			walletID:   testWalletID,
			getterErr:  errRead,
			wantErr:    errRead,
			wantCalled: true,
		},
		{
			name:     "rejects malformed id",
			walletID: "not-a-uuid",
			wantErr:  liberr.ErrUuidInvalid,
		},
		{
			name:     "rejects non-v7 id",
			walletID: "11111111-1111-4111-8111-111111111111",
			wantErr:  liberr.ErrUuidInvalid,
		},
		{
			name:     "rejects id without dashes",
			walletID: "0190a5a0000070008000000000000001",
			wantErr:  liberr.ErrUuidInvalid,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server, m := newTestServer(t)
			if test.wantCalled {
				m.getter.
					EXPECT().
					Get(gomock.Any(), walletID).
					Return(test.getterResp, test.getterErr)
			}

			resp, err := server.GetWallet(t.Context(), &walletv1.GetWalletRequest{
				WalletId: test.walletID,
			})
			if test.wantErr != nil {
				require.ErrorIs(t, err, test.wantErr)
				require.Nil(t, resp)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.wantResp.GetWallet().GetId(), resp.GetWallet().GetId())
			require.Equal(t, test.wantResp.GetWallet().GetOwnerId(), resp.GetWallet().GetOwnerId())
			require.Equal(t, test.wantResp.GetWallet().GetCurrency(), resp.GetWallet().GetCurrency())
			require.True(t, test.wantResp.GetWallet().GetCreatedAt().AsTime().Equal(resp.GetWallet().GetCreatedAt().AsTime()))
		})
	}
}

func TestGetBalance(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse(testWalletID)
	balance := account.Balance{
		Id:       walletID,
		Currency: "USD",
		Balance:  1050,
	}
	errRead := errors.New("get balance failed")

	for _, test := range []struct {
		name        string
		walletID    string
		balanceResp account.Balance
		balanceErr  error
		wantResp    *walletv1.GetBalanceResponse
		wantErr     error
		wantCalled  bool
	}{
		{
			name:        "returns the balance",
			walletID:    testWalletID,
			balanceResp: balance,
			wantResp: &walletv1.GetBalanceResponse{
				WalletId: testWalletID,
				Balance: &walletv1.Money{
					AmountMinor: 1050,
					Currency:    "USD",
				},
			},
			wantCalled: true,
		},
		{
			name:       "returns getter error",
			walletID:   testWalletID,
			balanceErr: errRead,
			wantErr:    errRead,
			wantCalled: true,
		},
		{
			name:     "rejects malformed id",
			walletID: "not-a-uuid",
			wantErr:  liberr.ErrUuidInvalid,
		},
		{
			name:     "rejects non-v7 id",
			walletID: "11111111-1111-4111-8111-111111111111",
			wantErr:  liberr.ErrUuidInvalid,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server, m := newTestServer(t)
			if test.wantCalled {
				m.balance.
					EXPECT().
					Get(gomock.Any(), walletID).
					Return(test.balanceResp, test.balanceErr)
			}

			resp, err := server.GetBalance(t.Context(), &walletv1.GetBalanceRequest{
				WalletId: test.walletID,
			})
			if test.wantErr != nil {
				require.ErrorIs(t, err, test.wantErr)
				require.Nil(t, resp)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.wantResp.GetWalletId(), resp.GetWalletId())
			require.Equal(t, test.wantResp.GetBalance().GetAmountMinor(), resp.GetBalance().GetAmountMinor())
			require.Equal(t, test.wantResp.GetBalance().GetCurrency(), resp.GetBalance().GetCurrency())
		})
	}
}
