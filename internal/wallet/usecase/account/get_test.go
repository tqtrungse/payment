package account_test

import (
	"database/sql"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	domainaccount "github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	accountusecase "github.com/tqtrungse/payment/internal/wallet/usecase/account"
	"github.com/tqtrungse/payment/internal/wallet/usecase/account/mocks"
)

func TestGetUsecase_Get(t *testing.T) {
	accountID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	ownerID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	accountInfo := domainaccount.Info{
		ID:            accountID,
		OwnerID:       &ownerID,
		Name:          "Cash",
		Currency:      "USD",
		NormalBalance: direction.Types.Debit,
		CreatedAt:     time.Date(2026, time.December, 26, 10, 0, 0, 0, time.UTC),
	}
	errRead := errors.New("read account failed")
	wrappedNoRows := fmt.Errorf("get account: %w", sql.ErrNoRows)

	otherID := uuid.MustParse("33333333-3333-3333-3333-333333333333")

	testCases := []struct {
		name           string
		readerAccounts map[uuid.UUID]domainaccount.Info
		readerErr      error
		wantInfo       domainaccount.Info
		wantErr        error
	}{
		{
			name:           "returns account",
			readerAccounts: map[uuid.UUID]domainaccount.Info{accountID: accountInfo},
			wantInfo:       accountInfo,
		},
		{
			name:           "returns not found when account is missing from result",
			readerAccounts: map[uuid.UUID]domainaccount.Info{otherID: accountInfo},
			wantErr:        accountusecase.ErrAccountNotFound,
		},
		{
			name:      "returns not found for empty result",
			readerErr: nil,
			wantErr:   accountusecase.ErrAccountNotFound,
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
				BatchGetAccounts(t.Context(), []uuid.UUID{accountID}).
				Return(testCase.readerAccounts, testCase.readerErr)

			usecase := accountusecase.NewGetUsecase(reader)
			gotInfo, err := usecase.Get(t.Context(), accountID)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Get() error = %v, want %v", err, testCase.wantErr)
			}
			if gotInfo != testCase.wantInfo {
				t.Fatalf("Get() info = %+v, want %+v", gotInfo, testCase.wantInfo)
			}
		})
	}
}
