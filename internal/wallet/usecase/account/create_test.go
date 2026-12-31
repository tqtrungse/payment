package account_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	httpaccount "github.com/tqtrungse/payment/internal/wallet/endpoint/http/account"
	accountusecase "github.com/tqtrungse/payment/internal/wallet/usecase/account"
	"github.com/tqtrungse/payment/internal/wallet/usecase/account/mocks"
)

func TestCreateUsecase_Create(t *testing.T) {
	ownerID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	accountID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	errCreate := errors.New("create account failed")

	testCases := []struct {
		name      string
		params    httpaccount.CreateAccountParams
		writerID  uuid.UUID
		writerErr error
		wantID    uuid.UUID
		wantErr   error
	}{
		{
			name: "returns created account ID",
			params: httpaccount.CreateAccountParams{
				OwnerID:       &ownerID,
				Name:          "Cash",
				Currency:      "USD",
				NormalBalance: direction.Types.Debit,
			},
			writerID: accountID,
			wantID:   accountID,
		},
		{
			name: "allows nil owner ID",
			params: httpaccount.CreateAccountParams{
				OwnerID:       nil,
				Name:          "Cash",
				Currency:      "USD",
				NormalBalance: direction.Types.Credit,
			},
			writerID: accountID,
			wantID:   accountID,
		},
		{
			name: "returns writer error",
			params: httpaccount.CreateAccountParams{
				OwnerID:       &ownerID,
				Name:          "Cash",
				Currency:      "USD",
				NormalBalance: direction.Types.Debit,
			},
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
			writer := mocks.NewMockAccWriter(controller)
			writer.
				EXPECT().
				CreateAccount(t.Context(), accountusecase.CreateAccountParams{
					OwnerID:       testCase.params.OwnerID,
					Name:          testCase.params.Name,
					Currency:      testCase.params.Currency,
					NormalBalance: testCase.params.NormalBalance,
				}).
				Return(testCase.writerID, testCase.writerErr)

			usecase := accountusecase.NewCreateUsecase(writer)
			gotID, err := usecase.Create(t.Context(), testCase.params)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, testCase.wantErr)
			}
			if gotID != testCase.wantID {
				t.Fatalf("Create() ID = %v, want %v", gotID, testCase.wantID)
			}
		})
	}
}
