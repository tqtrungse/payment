package ledger

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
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
	baseArg := func() port.CreateTransactionRequest {
		return port.CreateTransactionRequest{
			IdempotencyKey:    uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			SenderAccountID:   uuid.MustParse("22222222-2222-2222-2222-222222222222"),
			ReceiverAccountID: uuid.MustParse("33333333-3333-3333-3333-333333333333"),
			Description:       "transfer",
			Amount:            100,
			Currency:          "USD",
		}
	}

	// wantSum computes the SHA-256 of the documented canonical payload
	// independently of getFingerprint.
	wantSum := func(t *testing.T, arg port.CreateTransactionRequest) [sha256.Size]byte {
		t.Helper()
		payload, err := json.Marshal(struct {
			SenderAccountID   uuid.UUID `json:"sender_account_id,omitempty"`
			ReceiverAccountID uuid.UUID `json:"receiver_account_id,omitempty"`
			Description       string    `json:"description,omitempty"`
			Amount            int64     `json:"amount,omitempty"`
			Currency          string    `json:"currency,omitempty"`
		}{
			SenderAccountID:   arg.SenderAccountID,
			ReceiverAccountID: arg.ReceiverAccountID,
			Description:       arg.Description,
			Amount:            arg.Amount,
			Currency:          arg.Currency,
		})
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
		return sha256.Sum256(payload)
	}

	t.Run("matches sha256 of canonical payload", func(t *testing.T) {
		arg := baseArg()
		got, err := getFingerprint(&arg)
		if err != nil {
			t.Fatalf("getFingerprint() error = %v", err)
		}
		if want := wantSum(t, arg); got != want {
			t.Fatalf("getFingerprint() = %x, want %x", got, want)
		}
	})

	t.Run("pins the canonical payload encoding", func(t *testing.T) {
		arg := baseArg()
		got, err := getFingerprint(&arg)
		if err != nil {
			t.Fatalf("getFingerprint() error = %v", err)
		}
		const golden = "5d811a6f3aed7ef4fea4e0149e7499840b1d8d4bc29c2764d5e04718830b2324"
		if hex.EncodeToString(got[:]) != golden {
			t.Fatalf("getFingerprint() = %x, want %s", got, golden)
		}
	})

	t.Run("excludes idempotency key", func(t *testing.T) {
		arg := baseArg()
		first, err := getFingerprint(&arg)
		if err != nil {
			t.Fatalf("getFingerprint() error = %v", err)
		}

		arg.IdempotencyKey = uuid.MustParse("44444444-4444-4444-4444-444444444444")
		second, err := getFingerprint(&arg)
		if err != nil {
			t.Fatalf("getFingerprint() error = %v", err)
		}
		if first != second {
			t.Fatalf("getFingerprint() changed with IdempotencyKey: %x != %x", first, second)
		}
	})

	t.Run("changes when a request field changes", func(t *testing.T) {
		base := baseArg()
		want, err := getFingerprint(&base)
		if err != nil {
			t.Fatalf("getFingerprint() error = %v", err)
		}

		for _, testCase := range []struct {
			name   string
			change func(arg *port.CreateTransactionRequest)
		}{
			{
				name: "sender account",
				change: func(arg *port.CreateTransactionRequest) {
					arg.SenderAccountID = uuid.MustParse("55555555-5555-5555-5555-555555555555")
				},
			},
			{
				name: "receiver account",
				change: func(arg *port.CreateTransactionRequest) {
					arg.ReceiverAccountID = uuid.MustParse("55555555-5555-5555-5555-555555555555")
				},
			},
			{
				name:   "description",
				change: func(arg *port.CreateTransactionRequest) { arg.Description = "other" },
			},
			{
				name:   "amount",
				change: func(arg *port.CreateTransactionRequest) { arg.Amount = 101 },
			},
			{
				name:   "currency",
				change: func(arg *port.CreateTransactionRequest) { arg.Currency = "EUR" },
			},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				arg := baseArg()
				testCase.change(&arg)

				got, err := getFingerprint(&arg)
				if err != nil {
					t.Fatalf("getFingerprint() error = %v", err)
				}
				if got == want {
					t.Fatalf("getFingerprint() did not change when %s changed", testCase.name)
				}
			})
		}
	})

	t.Run("handles large payloads", func(t *testing.T) {
		arg := baseArg()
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
		arg := make([]port.CreateTransactionRequest, workers)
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
