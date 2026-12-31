package ledger

import (
	"errors"
	"testing"

	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
)

func TestPostingDirection(t *testing.T) {
	testCases := []struct {
		name     string
		normal   direction.Type
		increase bool
		want     direction.Type
		wantErr  error
	}{
		{
			name:     "debit-normal increases with debit",
			normal:   direction.Types.Debit,
			increase: true,
			want:     direction.Types.Debit,
		},
		{
			name:     "debit-normal decreases with credit",
			normal:   direction.Types.Debit,
			increase: false,
			want:     direction.Types.Credit,
		},
		{
			name:     "credit-normal increases with credit",
			normal:   direction.Types.Credit,
			increase: true,
			want:     direction.Types.Credit,
		},
		{
			name:     "credit-normal decreases with debit",
			normal:   direction.Types.Credit,
			increase: false,
			want:     direction.Types.Debit,
		},
		{
			name:     "unspecified normal balance is rejected",
			normal:   direction.Types.Unspecified,
			increase: true,
			want:     direction.Types.Unspecified,
			wantErr:  ErrNormalBalanceInvalid,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := postingDirection(testCase.normal, testCase.increase)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("postingDirection() error = %v, want %v", err, testCase.wantErr)
			}
			if got != testCase.want {
				t.Fatalf("postingDirection() = %v, want %v", got, testCase.want)
			}
		})
	}
}
