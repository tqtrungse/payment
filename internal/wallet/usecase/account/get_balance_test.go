package account_test

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	accountusecase "github.com/tqtrungse/payment/internal/wallet/usecase/account"
	"github.com/tqtrungse/payment/internal/wallet/usecase/account/mocks"
)

func TestGetAccountBalanceUsecase_Get(t *testing.T) {
	id := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	balanceResponse := accountusecase.GetAccountBalanceResponse{
		Id:       id,
		Name:     "Cash",
		Currency: "USD",
		Balance:  650,
	}
	errRead := errors.New("read account balance failed")
	wrappedNoRows := fmt.Errorf("get account balance: %w", sql.ErrNoRows)

	testCases := []struct {
		name       string
		readerResp accountusecase.GetAccountBalanceResponse
		readerErr  error
		wantResp   accountusecase.GetAccountBalanceResponse
		wantErr    error
	}{
		{
			name:       "returns account balance",
			readerResp: balanceResponse,
			wantResp:   balanceResponse,
		},
		{
			name:      "maps sql.ErrNoRows to ErrAccountNotFound",
			readerErr: sql.ErrNoRows,
			wantErr:   accountusecase.ErrAccountNotFound,
		},
		{
			name:      "maps wrapped sql.ErrNoRows to ErrAccountNotFound",
			readerErr: wrappedNoRows,
			wantErr:   accountusecase.ErrAccountNotFound,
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
			reader := mocks.NewMockAccReader(controller)
			reader.
				EXPECT().
				GetAccountBalance(t.Context(), id).
				Return(testCase.readerResp, testCase.readerErr)

			usecase := accountusecase.NewGetAccountBalanceUsecase(reader)
			gotResp, err := usecase.Get(t.Context(), id)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Get() error = %v, want %v", err, testCase.wantErr)
			}
			if gotResp != testCase.wantResp {
				t.Fatalf("Get() response = %+v, want %+v", gotResp, testCase.wantResp)
			}
		})
	}
}
