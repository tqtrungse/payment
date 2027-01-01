package account_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	accountusecase "github.com/tqtrungse/payment/internal/wallet/usecase/account"
	"github.com/tqtrungse/payment/internal/wallet/usecase/account/mocks"
)

func TestListByOwnerUseCase_List(t *testing.T) {
	ownerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	cashID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	revenueID := uuid.MustParse("33333333-3333-3333-3333-333333333333")

	cash := account.Info{
		ID:            cashID,
		OwnerID:       &ownerID,
		Name:          "Cash",
		Currency:      "USD",
		NormalBalance: direction.Types.Debit,
		CreatedAt:     time.Date(2026, time.December, 26, 10, 0, 0, 0, time.UTC),
	}
	revenue := account.Info{
		ID:            revenueID,
		OwnerID:       &ownerID,
		Name:          "Revenue",
		Currency:      "USD",
		NormalBalance: direction.Types.Credit,
		CreatedAt:     time.Date(2026, time.December, 27, 10, 0, 0, 0, time.UTC),
	}
	errRead := errors.New("list accounts by owner failed")

	testCases := []struct {
		name          string
		readerAccount []account.Info
		readerErr     error
		wantAccounts  []account.Info
		wantErr       error
	}{
		{
			name:          "returns accounts owned by owner",
			readerAccount: []account.Info{cash, revenue},
			wantAccounts:  []account.Info{cash, revenue},
		},
		{
			name:          "returns single account",
			readerAccount: []account.Info{cash},
			wantAccounts:  []account.Info{cash},
		},
		{
			name:          "returns empty list when owner has no accounts",
			readerAccount: []account.Info{},
			wantAccounts:  []account.Info{},
		},
		{
			name:          "returns nil list when reader returns nil",
			readerAccount: nil,
			wantAccounts:  nil,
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
				ListAccountsByOwner(t.Context(), ownerID).
				Return(testCase.readerAccount, testCase.readerErr)

			usecase := accountusecase.NewListByOwnerUsecase(reader)
			gotAccounts, err := usecase.List(t.Context(), ownerID)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("List() error = %v, want %v", err, testCase.wantErr)
			}
			if len(gotAccounts) != len(testCase.wantAccounts) {
				t.Fatalf("List() len = %d, want %d", len(gotAccounts), len(testCase.wantAccounts))
			}
			for i := range testCase.wantAccounts {
				if gotAccounts[i] != testCase.wantAccounts[i] {
					t.Fatalf("List()[%d] = %+v, want %+v", i, gotAccounts[i], testCase.wantAccounts[i])
				}
			}
			if testCase.wantAccounts == nil && gotAccounts != nil {
				t.Fatalf("List() = %#v, want nil", gotAccounts)
			}
		})
	}
}
