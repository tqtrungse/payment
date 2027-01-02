package wallet_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/tqtrungse/payment/internal/gateway/usecase/port"
	"github.com/tqtrungse/payment/internal/gateway/usecase/wallet"
	"github.com/tqtrungse/payment/internal/gateway/usecase/wallet/mocks"
)

func TestCreateUsecase_Create(t *testing.T) {
	walletID := uuid.MustParse("0190a5a0-0000-7000-8000-000000000001")
	errCreate := errors.New("create wallet failed")

	testCases := []struct {
		name      string
		req       port.CreateWalletRequest
		writerID  uuid.UUID
		writerErr error
		wantID    uuid.UUID
		wantErr   error
	}{
		{
			name:     "returns created wallet ID",
			req:      port.CreateWalletRequest{Currency: "USD"},
			writerID: walletID,
			wantID:   walletID,
		},
		{
			name:      "returns writer error",
			req:       port.CreateWalletRequest{Currency: "USD"},
			writerID:  uuid.Nil,
			writerErr: errCreate,
			wantID:    uuid.Nil,
			wantErr:   errCreate,
		},
	}

	controller := gomock.NewController(t)
	t.Cleanup(controller.Finish)

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			writer := mocks.NewMockWalletWriter(controller)
			writer.
				EXPECT().
				CreateWallet(gomock.Any(), wallet.CreateWalletParams{
					Currency: testCase.req.Currency,
				}).
				Return(testCase.writerID, testCase.writerErr)

			usecase := wallet.NewCreateUsecase(writer)
			gotID, err := usecase.Create(t.Context(), testCase.req)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, testCase.wantErr)
			}
			if gotID != testCase.wantID {
				t.Fatalf("Create() ID = %v, want %v", gotID, testCase.wantID)
			}
		})
	}
}
