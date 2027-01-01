package ledger

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	ledgerhttp "github.com/tqtrungse/payment/internal/wallet/endpoint/http/ledger"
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
			wantErr:  liberr.ErrNormalBalanceInvalid,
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

func TestGetFingerprint(t *testing.T) {
	baseArg := func() ledgerhttp.CreateTransactionParams {
		return ledgerhttp.CreateTransactionParams{
			IdempotenceKey:    uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			SenderAccountID:   uuid.MustParse("22222222-2222-2222-2222-222222222222"),
			ReceiverAccountID: uuid.MustParse("33333333-3333-3333-3333-333333333333"),
			Description:       "transfer",
			Amount:            100,
			Currency:          "USD",
		}
	}

	wantSum := func(t *testing.T, arg ledgerhttp.CreateTransactionParams) [sha256.Size]byte {
		t.Helper()
		payload, err := json.Marshal(arg)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
		return sha256.Sum256(payload)
	}

	t.Run("matches sha256 of easyjson payload", func(t *testing.T) {
		arg := baseArg()
		got, err := getFingerprint(&arg)
		if err != nil {
			t.Fatalf("getFingerprint() error = %v", err)
		}
		if want := wantSum(t, arg); got != want {
			t.Fatalf("getFingerprint() = %x, want %x", got, want)
		}
	})

	t.Run("excludes idempotency key", func(t *testing.T) {
		arg := baseArg()
		first, err := getFingerprint(&arg)
		if err != nil {
			t.Fatalf("getFingerprint() error = %v", err)
		}

		arg.IdempotenceKey = uuid.MustParse("44444444-4444-4444-4444-444444444444")
		second, err := getFingerprint(&arg)
		if err != nil {
			t.Fatalf("getFingerprint() error = %v", err)
		}
		if first != second {
			t.Fatalf("getFingerprint() changed with IdempotenceKey: %x != %x", first, second)
		}
	})

	t.Run("hashes payloads larger than one buffer chunk", func(t *testing.T) {
		arg := baseArg()
		// 512 '<' escape to 6 bytes each (\u003c), exceeding the 1024-byte
		// first easyjson buffer chunk.
		arg.Description = strings.Repeat("<", 512)

		got, err := getFingerprint(&arg)
		if err != nil {
			t.Fatalf("getFingerprint() error = %v", err)
		}
		if want := wantSum(t, arg); got != want {
			t.Fatalf("getFingerprint() = %x, want %x", got, want)
		}
	})

	t.Run("is safe for concurrent use with large payloads", func(t *testing.T) {
		const workers = 16
		const iterations = 50

		want := make([][sha256.Size]byte, workers)
		arg := make([]ledgerhttp.CreateTransactionParams, workers)
		for i := range workers {
			arg[i] = baseArg()
			arg[i].Description = strings.Repeat("x", 600) + uuid.NewString()
			want[i] = wantSum(t, arg[i])
		}

		var wg sync.WaitGroup
		for i := range workers {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				for range iterations {
					got, err := getFingerprint(&arg[i])
					if err != nil {
						t.Errorf("getFingerprint() error = %v", err)
						return
					}
					if got != want[i] {
						t.Errorf("getFingerprint() = %x, want %x", got, want[i])
						return
					}
				}
			}(i)
		}
		wg.Wait()
	})
}
