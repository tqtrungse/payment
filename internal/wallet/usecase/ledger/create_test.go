package ledger_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"go.uber.org/mock/gomock"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
	"github.com/tqtrungse/payment/internal/wallet/usecase/ledger"
	"github.com/tqtrungse/payment/internal/wallet/usecase/ledger/mocks"
	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
)

type txCtxKey struct{}

type fixture struct {
	arg       port.CreateTransactionRequest
	sender    account.Info
	receiver  account.Info
	accounts  map[uuid.UUID]account.Info
	wantFp    []byte
	tranID    transaction.ID
	createdAt time.Time
}

func newFixture(t *testing.T) fixture {
	t.Helper()

	senderID := uuid.MustParse("11111111-1111-1111-1111-111111111111")
	receiverID := uuid.MustParse("22222222-2222-2222-2222-222222222222")
	idempotencyKey := uuid.MustParse("33333333-3333-3333-3333-333333333333")

	arg := port.CreateTransactionRequest{
		IdempotencyKey:    idempotencyKey,
		SenderAccountID:   senderID,
		ReceiverAccountID: receiverID,
		Description:       "transfer",
		Amount:            100,
		Currency:          "USD",
	}

	sender := account.Info{
		ID:            senderID,
		Name:          "Cash",
		Currency:      "USD",
		NormalBalance: direction.Types.Debit,
	}
	receiver := account.Info{
		ID:            receiverID,
		Name:          "Revenue",
		Currency:      "USD",
		NormalBalance: direction.Types.Debit,
	}

	return fixture{
		arg:       arg,
		sender:    sender,
		receiver:  receiver,
		accounts:  map[uuid.UUID]account.Info{senderID: sender, receiverID: receiver},
		wantFp:    expectedFingerprint(t, arg),
		tranID:    transaction.ID(42),
		createdAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	}
}

// expectedFingerprint computes the fingerprint independently of getFingerprint
// from the documented canonical payload. It must not include the idempotency
// key.
func expectedFingerprint(t *testing.T, arg port.CreateTransactionRequest) []byte {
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
	sum := sha256.Sum256(payload)
	return sum[:]
}

type usecaseMocks struct {
	txManager   *mocks.MockTxManager
	tranWriter  *mocks.MockTransactionWriter
	entryWriter *mocks.MockEntryWriter
	accReader   *mocks.MockAccountReader
	idemWriter  *mocks.MockIdempotencyRecordWriter
	idemReader  *mocks.MockIdempotencyRecordReader
	usecase     port.TransactionCreator
}

func newUsecaseMocks(t *testing.T, fx fixture) usecaseMocks {
	t.Helper()

	ctrl := gomock.NewController(t)
	t.Cleanup(ctrl.Finish)

	m := usecaseMocks{
		txManager:   mocks.NewMockTxManager(ctrl),
		tranWriter:  mocks.NewMockTransactionWriter(ctrl),
		entryWriter: mocks.NewMockEntryWriter(ctrl),
		accReader:   mocks.NewMockAccountReader(ctrl),
		idemWriter:  mocks.NewMockIdempotencyRecordWriter(ctrl),
		idemReader:  mocks.NewMockIdempotencyRecordReader(ctrl),
	}
	// The fake transaction manager runs fn with a marked transaction context.
	m.txManager.
		EXPECT().
		Transaction(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(context.WithValue(ctx, txCtxKey{}, true))
		}).
		AnyTimes()

	m.usecase = ledger.NewCreateTransactionUsecase(
		m.txManager,
		m.tranWriter,
		m.entryWriter,
		m.accReader,
		m.idemWriter,
		m.idemReader,
	)
	return m
}

func expectCreateIdempotencyRecord(
	t *testing.T,
	m usecaseMocks,
	fx fixture,
	created bool,
	err error,
) {
	t.Helper()

	m.idemWriter.
		EXPECT().
		CreateIdempotencyRecord(gomock.Any(), gomock.Any()).
		DoAndReturn(func(ctx context.Context, got ledger.CreateIdempotencyRecordParams) (bool, error) {
			if ctx.Value(txCtxKey{}) != true {
				t.Errorf("CreateIdempotencyRecord() called without the transaction context")
			}
			if got.SenderAccountID != fx.arg.SenderAccountID {
				t.Errorf("CreateIdempotencyRecord() SenderAccountID = %v, want %v", got.SenderAccountID, fx.arg.SenderAccountID)
			}
			if got.IdempotencyKey != fx.arg.IdempotencyKey {
				t.Errorf("CreateIdempotencyRecord() IdempotencyKey = %v, want %v", got.IdempotencyKey, fx.arg.IdempotencyKey)
			}
			if !bytes.Equal(got.Fingerprint, fx.wantFp) {
				t.Errorf("CreateIdempotencyRecord() Fingerprint = %x, want %x", got.Fingerprint, fx.wantFp)
			}
			return created, err
		})
}

func expectGetIdempotencyRecord(
	t *testing.T,
	m usecaseMocks,
	fx fixture,
	record ledger.GetIdempotencyRecord,
	err error,
) {
	t.Helper()

	m.idemReader.
		EXPECT().
		GetIdempotencyRecord(gomock.Any(), ledger.GetIdempotencyRecordParams{
			SenderAccountID: fx.arg.SenderAccountID,
			IdempotencyKey:  fx.arg.IdempotencyKey,
		}).
		Return(record, err)
}

func expectBatchGetAccounts(t *testing.T, m usecaseMocks, fx fixture, accounts map[uuid.UUID]account.Info, err error) {
	t.Helper()

	m.accReader.
		EXPECT().
		BatchGetAccounts(gomock.Any(), []uuid.UUID{fx.arg.SenderAccountID, fx.arg.ReceiverAccountID}).
		Return(accounts, err)
}

func expectCreateTransaction(t *testing.T, m usecaseMocks, fx fixture, tranID transaction.ID, createdAt time.Time, err error) {
	t.Helper()

	m.tranWriter.
		EXPECT().
		CreateTransaction(gomock.Any(), ledger.CreateTransactionRecordParams{
			Description: fx.arg.Description,
		}).
		Return(tranID, createdAt, err)
}

func expectCreateEntries(t *testing.T, m usecaseMocks, fx fixture) {
	t.Helper()

	// Debit-normal sender decreases -> Credit.
	m.entryWriter.
		EXPECT().
		CreateEntry(gomock.Any(), ledger.CreateEntryParams{
			TransactionID: fx.tranID,
			AccountID:     fx.sender.ID,
			Direction:     direction.Types.Credit,
			Amount:        fx.arg.Amount,
			Currency:      fx.arg.Currency,
			CreatedAt:     fx.createdAt,
		}).
		Return(transaction.EntryID(1), nil)

	// Debit-normal receiver increases -> Debit.
	m.entryWriter.
		EXPECT().
		CreateEntry(gomock.Any(), ledger.CreateEntryParams{
			TransactionID: fx.tranID,
			AccountID:     fx.receiver.ID,
			Direction:     direction.Types.Debit,
			Amount:        fx.arg.Amount,
			Currency:      fx.arg.Currency,
			CreatedAt:     fx.createdAt,
		}).
		Return(transaction.EntryID(2), nil)
}

func expectCompleteIdempotencyRecord(t *testing.T, m usecaseMocks, fx fixture, err error) {
	t.Helper()

	m.idemWriter.
		EXPECT().
		CompleteIdempotencyRecord(gomock.Any(), ledger.CompleteIdempotencyRecordParams{
			SenderAccountID: fx.arg.SenderAccountID,
			IdempotencyKey:  fx.arg.IdempotencyKey,
			TransactionID:   fx.tranID,
		}).
		Return(err)
}

func TestCreateTransactionUsecase_Create(t *testing.T) {
	t.Run("creates transaction and entries for a new idempotency key", func(t *testing.T) {
		fx := newFixture(t)
		m := newUsecaseMocks(t, fx)

		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectCreateTransaction(t, m, fx, fx.tranID, fx.createdAt, nil)
		expectCreateEntries(t, m, fx)
		expectCompleteIdempotencyRecord(t, m, fx, nil)

		gotID, err := m.usecase.Create(t.Context(), fx.arg)
		if err != nil {
			t.Fatalf("Create() error = %v, want nil", err)
		}
		if gotID != fx.tranID {
			t.Fatalf("Create() ID = %v, want %v", gotID, fx.tranID)
		}
	})

	t.Run("returns stored transaction on idempotent replay", func(t *testing.T) {
		fx := newFixture(t)
		m := newUsecaseMocks(t, fx)

		storedID := transaction.ID(99)
		expectCreateIdempotencyRecord(t, m, fx, false, nil)
		expectGetIdempotencyRecord(t, m, fx, ledger.GetIdempotencyRecord{
			Fingerprint:   fx.wantFp,
			TransactionID: &storedID,
		}, nil)

		gotID, err := m.usecase.Create(t.Context(), fx.arg)
		if err != nil {
			t.Fatalf("Create() error = %v, want nil", err)
		}
		if gotID != storedID {
			t.Fatalf("Create() ID = %v, want %v", gotID, storedID)
		}
	})

	t.Run("fingerprint ignores idempotency key", func(t *testing.T) {
		fx := newFixture(t)
		m := newUsecaseMocks(t, fx)

		replay := fx
		replay.arg.IdempotencyKey = uuid.MustParse("44444444-4444-4444-4444-444444444444")
		// Expected fingerprint is computed from params with json:"-" on
		// IdempotencyKey, so a different key must not change the fingerprint.
		replay.wantFp = expectedFingerprint(t, replay.arg)
		if !bytes.Equal(replay.wantFp, fx.wantFp) {
			t.Fatalf("test setup: fingerprint must not depend on IdempotencyKey")
		}

		storedID := transaction.ID(99)
		expectCreateIdempotencyRecord(t, m, replay, false, nil)
		expectGetIdempotencyRecord(t, m, replay, ledger.GetIdempotencyRecord{
			Fingerprint:   replay.wantFp,
			TransactionID: &storedID,
		}, nil)

		gotID, err := m.usecase.Create(t.Context(), replay.arg)
		if err != nil {
			t.Fatalf("Create() error = %v, want nil", err)
		}
		if gotID != storedID {
			t.Fatalf("Create() ID = %v, want %v", gotID, storedID)
		}
	})

	t.Run("hashes large payloads", func(t *testing.T) {
		fx := newFixture(t)
		// 512 '<' characters escape to 6 bytes each (\u003c), producing a large
		// JSON payload with escape sequences.
		fx.arg.Description = strings.Repeat("<", 512)
		fx.wantFp = expectedFingerprint(t, fx.arg)
		m := newUsecaseMocks(t, fx)

		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectCreateTransaction(t, m, fx, fx.tranID, fx.createdAt, nil)
		expectCreateEntries(t, m, fx)
		expectCompleteIdempotencyRecord(t, m, fx, nil)

		gotID, err := m.usecase.Create(t.Context(), fx.arg)
		if err != nil {
			t.Fatalf("Create() error = %v, want nil", err)
		}
		if gotID != fx.tranID {
			t.Fatalf("Create() ID = %v, want %v", gotID, fx.tranID)
		}
	})
}

func TestCreateTransactionUsecase_Create_IdempotencyErrors(t *testing.T) {
	storedID := transaction.ID(99)
	errUnexpected := errors.New("unexpected error")
	differentFp := bytes.Repeat([]byte{0xFF}, sha256.Size)

	testCases := []struct {
		name      string
		created   bool
		createErr error
		getRecord ledger.GetIdempotencyRecord
		getErr    error
		expectGet bool
		wantErr   error
	}{
		{
			name:      "reserves key fails",
			createErr: errUnexpected,
			wantErr:   errUnexpected,
		},
		{
			name:    "rejects reused key with different fingerprint",
			created: false,
			getRecord: ledger.GetIdempotencyRecord{
				Fingerprint:   differentFp,
				TransactionID: &storedID,
			},
			expectGet: true,
			wantErr:   liberr.ErrIdempotencyKeyReuse,
		},
		{
			name:    "rejects record whose transaction is not completed",
			created: false,
			getRecord: ledger.GetIdempotencyRecord{
				Fingerprint:   nil,
				TransactionID: nil,
			},
			expectGet: true,
			wantErr:   liberr.ErrTransactionProcess,
		},
		{
			name:      "maps ErrNotFound to expired transaction",
			created:   false,
			getErr:    liberr.ErrNotFound,
			expectGet: true,
			wantErr:   liberr.ErrTransactionExpired,
		},
		{
			name:      "maps wrapped ErrNotFound to expired transaction",
			created:   false,
			getErr:    fmt.Errorf("get idempotency record: %w", liberr.ErrNotFound),
			expectGet: true,
			wantErr:   liberr.ErrTransactionExpired,
		},
		{
			name:      "returns get record error",
			created:   false,
			getErr:    errUnexpected,
			expectGet: true,
			wantErr:   errUnexpected,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fx := newFixture(t)
			m := newUsecaseMocks(t, fx)

			expectCreateIdempotencyRecord(t, m, fx, testCase.created, testCase.createErr)
			if testCase.expectGet {
				expectGetIdempotencyRecord(t, m, fx, testCase.getRecord, testCase.getErr)
			}

			gotID, err := m.usecase.Create(t.Context(), fx.arg)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, testCase.wantErr)
			}
			if gotID != 0 {
				t.Fatalf("Create() ID = %v, want 0", gotID)
			}
		})
	}
}

func TestCreateTransactionUsecase_Create_AccountErrors(t *testing.T) {
	errUnexpected := errors.New("batch get accounts failed")

	testCases := []struct {
		name     string
		accounts func(fx fixture) map[uuid.UUID]account.Info
		readErr  error
		wantErr  error
	}{
		{
			name: "sender account not found",
			accounts: func(fx fixture) map[uuid.UUID]account.Info {
				return map[uuid.UUID]account.Info{fx.receiver.ID: fx.receiver}
			},
			wantErr: liberr.ErrNotFound,
		},
		{
			name: "receiver account not found",
			accounts: func(fx fixture) map[uuid.UUID]account.Info {
				return map[uuid.UUID]account.Info{fx.sender.ID: fx.sender}
			},
			wantErr: liberr.ErrNotFound,
		},
		{
			name:     "returns reader error",
			accounts: func(fx fixture) map[uuid.UUID]account.Info { return nil },
			readErr:  errUnexpected,
			wantErr:  errUnexpected,
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			fx := newFixture(t)
			m := newUsecaseMocks(t, fx)

			expectCreateIdempotencyRecord(t, m, fx, true, nil)
			expectBatchGetAccounts(t, m, fx, testCase.accounts(fx), testCase.readErr)

			gotID, err := m.usecase.Create(t.Context(), fx.arg)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("Create() error = %v, want %v", err, testCase.wantErr)
			}
			if gotID != 0 {
				t.Fatalf("Create() ID = %v, want 0", gotID)
			}
		})
	}
}

func TestCreateTransactionUsecase_Create_WriteErrors(t *testing.T) {
	errUnexpected := errors.New("write failed")

	t.Run("returns create transaction error", func(t *testing.T) {
		fx := newFixture(t)
		m := newUsecaseMocks(t, fx)

		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectCreateTransaction(t, m, fx, 0, time.Time{}, errUnexpected)

		gotID, err := m.usecase.Create(t.Context(), fx.arg)
		if !errors.Is(err, errUnexpected) {
			t.Fatalf("Create() error = %v, want %v", err, errUnexpected)
		}
		if gotID != 0 {
			t.Fatalf("Create() ID = %v, want 0", gotID)
		}
	})

	t.Run("returns first entry error", func(t *testing.T) {
		fx := newFixture(t)
		m := newUsecaseMocks(t, fx)

		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectCreateTransaction(t, m, fx, fx.tranID, fx.createdAt, nil)
		m.entryWriter.
			EXPECT().
			CreateEntry(gomock.Any(), ledger.CreateEntryParams{
				TransactionID: fx.tranID,
				AccountID:     fx.sender.ID,
				Direction:     direction.Types.Credit,
				Amount:        fx.arg.Amount,
				Currency:      fx.arg.Currency,
				CreatedAt:     fx.createdAt,
			}).
			Return(transaction.EntryID(0), errUnexpected)

		_, err := m.usecase.Create(t.Context(), fx.arg)
		if !errors.Is(err, errUnexpected) {
			t.Fatalf("Create() error = %v, want %v", err, errUnexpected)
		}
	})

	t.Run("returns second entry error", func(t *testing.T) {
		fx := newFixture(t)
		m := newUsecaseMocks(t, fx)

		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectCreateTransaction(t, m, fx, fx.tranID, fx.createdAt, nil)
		m.entryWriter.
			EXPECT().
			CreateEntry(gomock.Any(), ledger.CreateEntryParams{
				TransactionID: fx.tranID,
				AccountID:     fx.sender.ID,
				Direction:     direction.Types.Credit,
				Amount:        fx.arg.Amount,
				Currency:      fx.arg.Currency,
				CreatedAt:     fx.createdAt,
			}).
			Return(transaction.EntryID(1), nil)

		m.entryWriter.
			EXPECT().
			CreateEntry(gomock.Any(), ledger.CreateEntryParams{
				TransactionID: fx.tranID,
				AccountID:     fx.receiver.ID,
				Direction:     direction.Types.Debit,
				Amount:        fx.arg.Amount,
				Currency:      fx.arg.Currency,
				CreatedAt:     fx.createdAt,
			}).
			Return(transaction.EntryID(0), errUnexpected)

		_, err := m.usecase.Create(t.Context(), fx.arg)
		if !errors.Is(err, errUnexpected) {
			t.Fatalf("Create() error = %v, want %v", err, errUnexpected)
		}
	})

	t.Run("returns complete idempotency error", func(t *testing.T) {
		fx := newFixture(t)
		m := newUsecaseMocks(t, fx)

		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectCreateTransaction(t, m, fx, fx.tranID, fx.createdAt, nil)
		expectCreateEntries(t, m, fx)
		expectCompleteIdempotencyRecord(t, m, fx, errUnexpected)

		_, err := m.usecase.Create(t.Context(), fx.arg)
		if !errors.Is(err, errUnexpected) {
			t.Fatalf("Create() error = %v, want %v", err, errUnexpected)
		}
	})
}

func TestCreateTransactionUsecase_Create_RetriesOnDuplicatedPrimaryKey(t *testing.T) {
	t.Run("retries after duplicated transaction primary key", func(t *testing.T) {
		fx := newFixture(t)
		m := newUsecaseMocks(t, fx)

		// The failed attempt rolls back, so the idempotency reservation is
		// attempted again on the retry.
		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectCreateTransaction(t, m, fx, 0, time.Time{}, liberr.ErrDuplicateKey)
		expectCreateTransaction(t, m, fx, fx.tranID, fx.createdAt, nil)
		expectCreateEntries(t, m, fx)
		expectCompleteIdempotencyRecord(t, m, fx, nil)

		gotID, err := m.usecase.Create(t.Context(), fx.arg)
		if err != nil {
			t.Fatalf("Create() error = %v, want nil", err)
		}
		if gotID != fx.tranID {
			t.Fatalf("Create() ID = %v, want %v", gotID, fx.tranID)
		}
	})

	t.Run("retries after duplicated entry primary key", func(t *testing.T) {
		fx := newFixture(t)
		m := newUsecaseMocks(t, fx)

		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectCreateIdempotencyRecord(t, m, fx, true, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectBatchGetAccounts(t, m, fx, fx.accounts, nil)
		expectCreateTransaction(t, m, fx, fx.tranID, fx.createdAt, nil)
		// First attempt: first entry succeeds, second hits a duplicate key.
		m.entryWriter.
			EXPECT().
			CreateEntry(gomock.Any(), ledger.CreateEntryParams{
				TransactionID: fx.tranID,
				AccountID:     fx.sender.ID,
				Direction:     direction.Types.Credit,
				Amount:        fx.arg.Amount,
				Currency:      fx.arg.Currency,
				CreatedAt:     fx.createdAt,
			}).
			Return(transaction.EntryID(1), nil)

		m.entryWriter.
			EXPECT().
			CreateEntry(gomock.Any(), ledger.CreateEntryParams{
				TransactionID: fx.tranID,
				AccountID:     fx.receiver.ID,
				Direction:     direction.Types.Debit,
				Amount:        fx.arg.Amount,
				Currency:      fx.arg.Currency,
				CreatedAt:     fx.createdAt,
			}).
			Return(transaction.EntryID(0), liberr.ErrDuplicateKey)

		// Second attempt succeeds end to end.
		expectCreateTransaction(t, m, fx, fx.tranID, fx.createdAt, nil)
		expectCreateEntries(t, m, fx)
		expectCompleteIdempotencyRecord(t, m, fx, nil)

		gotID, err := m.usecase.Create(t.Context(), fx.arg)
		if err != nil {
			t.Fatalf("Create() error = %v, want nil", err)
		}
		if gotID != fx.tranID {
			t.Fatalf("Create() ID = %v, want %v", gotID, fx.tranID)
		}
	})
}
