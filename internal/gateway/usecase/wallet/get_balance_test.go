package wallet_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
	"github.com/tqtrungse/payment/internal/gateway/usecase/wallet"
	"github.com/tqtrungse/payment/internal/gateway/usecase/wallet/mocks"
)

func TestGetBalanceUsecase_Get(t *testing.T) {
	walletID := uuid.MustParse("0190a5a0-0000-7000-8000-000000000001")
	errRead := errors.New("get balance failed")
	balance := domainwallet.Balance{
		WalletID:    walletID,
		AmountMinor: 1050,
		Currency:    "USD",
	}

	testCases := []struct {
		name       string
		readerResp domainwallet.Balance
		readerErr  error
		wantResp   domainwallet.Balance
		wantErr    error
	}{
		{
			name:       "returns balance",
			readerResp: balance,
			wantResp:   balance,
		},
		{
			name:      "returns reader error",
			readerErr: errRead,
			wantErr:   errRead,
		},
	}

	controller := gomock.NewController(t)
	t.Cleanup(controller.Finish)

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			reader := mocks.NewMockWalletBalanceReader(controller)
			reader.
				EXPECT().
				GetBalance(gomock.Any(), wallet.GetBalanceParams{ID: walletID}).
				Return(testCase.readerResp, testCase.readerErr)

			usecase := wallet.NewGetBalanceUsecase(reader)
			gotResp, err := usecase.Get(t.Context(), walletID)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Get() error = %v, want %v", err, testCase.wantErr)
			}
			if gotResp != testCase.wantResp {
				t.Fatalf("Get() response = %+v, want %+v", gotResp, testCase.wantResp)
			}
		})
	}
}
