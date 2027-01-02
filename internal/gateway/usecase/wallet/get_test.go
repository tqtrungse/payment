package wallet_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
	"github.com/tqtrungse/payment/internal/gateway/usecase/wallet"
	"github.com/tqtrungse/payment/internal/gateway/usecase/wallet/mocks"
)

func TestGetUsecase_Get(t *testing.T) {
	walletID := uuid.MustParse("0190a5a0-0000-7000-8000-000000000001")
	errRead := errors.New("get wallet failed")
	walletInfo := domainwallet.Info{
		ID:        walletID,
		OwnerID:   uuid.MustParse("0190a5a0-0000-7000-8000-000000000002").String(),
		Currency:  "USD",
		CreatedAt: time.Date(2026, time.December, 26, 10, 0, 0, 0, time.UTC),
	}

	testCases := []struct {
		name       string
		readerResp domainwallet.Info
		readerErr  error
		wantResp   domainwallet.Info
		wantErr    error
	}{
		{
			name:       "returns wallet",
			readerResp: walletInfo,
			wantResp:   walletInfo,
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
			reader := mocks.NewMockWalletReader(controller)
			reader.
				EXPECT().
				GetWallet(gomock.Any(), wallet.GetWalletParams{ID: walletID}).
				Return(testCase.readerResp, testCase.readerErr)

			usecase := wallet.NewGetUsecase(reader)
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
