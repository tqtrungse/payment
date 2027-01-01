package ledger

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mailru/easyjson/jwriter"

	libsql "github.com/tqtrungse/payment/internal/platform/database/sql"
	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
	ledgerhttp "github.com/tqtrungse/payment/internal/wallet/endpoint/http/ledger"
)

type CreateTransactionUsecase struct {
	db                *sql.DB
	tranWriter        TransactionWriter
	entryWriter       EntryWriter
	accReader         AccountReader
	idempotencyWriter IdempotencyRecordWriter
	idempotencyReader IdempotencyRecordReader
}

func NewCreateTransactionUsecase(
	db *sql.DB,
	tranWriter TransactionWriter,
	entryWriter EntryWriter,
	accReader AccountReader,
	idempotencyWriter IdempotencyRecordWriter,
	idempotencyReader IdempotencyRecordReader,
) *CreateTransactionUsecase {
	return &CreateTransactionUsecase{
		db:                db,
		tranWriter:        tranWriter,
		entryWriter:       entryWriter,
		accReader:         accReader,
		idempotencyWriter: idempotencyWriter,
		idempotencyReader: idempotencyReader,
	}
}

func (p *CreateTransactionUsecase) Create(ctx context.Context, arg ledgerhttp.CreateTransactionParams) (transaction.ID, error) {
	fingerprint, err := getFingerprint(&arg)
	if err != nil {
		return 0, err
	}

	transactionID, err := p.create(ctx, &arg, fingerprint[:])
	if err == nil {
		return transactionID, nil
	}
	if errors.Is(err, liberr.ErrDuplicateKey) {
		return p.create(ctx, &arg, fingerprint[:])
	}
	return 0, err
}

func (p *CreateTransactionUsecase) create(
	ctx context.Context,
	arg *ledgerhttp.CreateTransactionParams,
	fingerprint []byte,
) (transaction.ID, error) {
	var transactionID transaction.ID
	var createdAt time.Time

	err := libsql.Transaction(ctx, p.db, func(txCtx context.Context) error {
		created, err := p.idempotencyWriter.CreateIdempotencyRecord(txCtx, CreateIdempotencyRecordParams{
			SenderAccountID: arg.SenderAccountID,
			IdempotencyKey:  arg.IdempotenceKey,
			Fingerprint:     fingerprint,
		})
		if err != nil {
			return err
		}

		if !created {
			idempotence, getErr := p.idempotencyReader.GetIdempotencyRecord(txCtx, GetIdempotencyRecordParams{
				SenderAccountID: arg.SenderAccountID,
				IdempotencyKey:  arg.IdempotenceKey,
			})
			if getErr != nil {
				if errors.Is(getErr, sql.ErrNoRows) {
					return liberr.ErrTransactionExpired // cron job deleted expired transactions
				}
				return getErr
			}
			if idempotence.TransactionID == nil {
				return liberr.ErrTransactionProcess
			}
			if !bytes.Equal(idempotence.Fingerprint, fingerprint) {
				return liberr.ErrIdempotencyKeyReuse
			}
			transactionID = *idempotence.TransactionID
			return nil
		}

		senderAccount, receiverAccount, err := p.getAccounts(txCtx, arg.SenderAccountID, arg.ReceiverAccountID)
		if err != nil {
			return err
		}

		senderDirection, err := postingDirection(senderAccount.NormalBalance, false)
		if err != nil {
			return err
		}

		receiverDirection, err := postingDirection(receiverAccount.NormalBalance, true)
		if err != nil {
			return err
		}

		transactionID, createdAt, err = p.tranWriter.CreateTransaction(txCtx, CreateTransactionParams{
			Description: arg.Description,
		})
		if err != nil {
			return err
		}

		entry1 := CreateEntryParams{
			TransactionID: transactionID,
			AccountID:     arg.SenderAccountID,
			Direction:     senderDirection,
			Amount:        arg.Amount,
			Currency:      arg.Currency,
			CreatedAt:     createdAt,
		}

		entry2 := CreateEntryParams{
			TransactionID: transactionID,
			AccountID:     arg.ReceiverAccountID,
			Direction:     receiverDirection,
			Amount:        arg.Amount,
			Currency:      arg.Currency,
			CreatedAt:     createdAt,
		}
		if bytes.Compare(arg.SenderAccountID[:], arg.ReceiverAccountID[:]) > 0 {
			entry1, entry2 = entry2, entry1
		}

		if _, err = p.entryWriter.CreateEntry(txCtx, entry1); err != nil {
			return err
		}

		if _, err = p.entryWriter.CreateEntry(txCtx, entry2); err != nil {
			return err
		}

		if err = p.idempotencyWriter.CompleteIdempotencyRecord(txCtx, CompleteIdempotencyRecordParams{
			SenderAccountID: arg.SenderAccountID,
			IdempotencyKey:  arg.IdempotenceKey,
			TransactionID:   transactionID,
		}); err != nil {
			return err
		}
		return nil
	})
	return transactionID, err
}

func (p *CreateTransactionUsecase) getAccounts(txCtx context.Context, senderAccountID, receiverAccountID uuid.UUID) (account.Info, account.Info, error) {
	accounts, err := p.accReader.BatchGetAccounts(txCtx, []uuid.UUID{senderAccountID, receiverAccountID})
	if err != nil {
		return account.Info{}, account.Info{}, err
	}

	senderAccount, ok := accounts[senderAccountID]
	if !ok {
		return account.Info{}, account.Info{}, fmt.Errorf("%w: get sender account %s", liberr.ErrNotFound, senderAccountID.String())
	}

	receiverAccount, ok := accounts[receiverAccountID]
	if !ok {
		return account.Info{}, account.Info{}, fmt.Errorf("%w: get receiver account %s", liberr.ErrNotFound, receiverAccountID.String())
	}
	return senderAccount, receiverAccount, nil
}

func postingDirection(normal direction.Type, increase bool) (direction.Type, error) {
	switch normal {
	case direction.Types.Debit:
		if increase {
			return direction.Types.Debit, nil
		}
		return direction.Types.Credit, nil

	case direction.Types.Credit:
		if increase {
			return direction.Types.Credit, nil
		}
		return direction.Types.Debit, nil

	default:
		return direction.Types.Unspecified, liberr.ErrNormalBalanceInvalid
	}
}

func getFingerprint(arg *ledgerhttp.CreateTransactionParams) ([sha256.Size]byte, error) {
	var (
		sum [sha256.Size]byte
		w   jwriter.Writer
	)

	arg.MarshalEasyJSON(&w)
	if w.Error != nil {
		return sum, fmt.Errorf("%w: marshal fingerprint: %w", liberr.ErrInternal, w.Error)
	}

	h := sha256.New()
	if _, err := w.DumpTo(h); err != nil {
		return sum, fmt.Errorf("%w: write fingerprint: %w", liberr.ErrInternal, err)
	}

	h.Sum(sum[:0])
	return sum, nil
}
