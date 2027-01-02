package ledger

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
)

type createTransactionUsecase struct {
	txManager         TxManager
	tranWriter        TransactionWriter
	entryWriter       EntryWriter
	accReader         AccountReader
	idempotencyWriter IdempotencyRecordWriter
	idempotencyReader IdempotencyRecordReader
}

func NewCreateTransactionUsecase(
	txManager TxManager,
	tranWriter TransactionWriter,
	entryWriter EntryWriter,
	accReader AccountReader,
	idempotencyWriter IdempotencyRecordWriter,
	idempotencyReader IdempotencyRecordReader,
) port.TransactionCreator {
	return &createTransactionUsecase{
		txManager:         txManager,
		tranWriter:        tranWriter,
		entryWriter:       entryWriter,
		accReader:         accReader,
		idempotencyWriter: idempotencyWriter,
		idempotencyReader: idempotencyReader,
	}
}

func (p *createTransactionUsecase) Create(ctx context.Context, req port.CreateTransactionRequest) (transaction.ID, error) {
	fingerprint, err := getFingerprint(&req)
	if err != nil {
		return 0, err
	}

	transactionID, err := p.create(ctx, &req, fingerprint[:])
	if err == nil {
		return transactionID, nil
	}
	if errors.Is(err, liberr.ErrDuplicateKey) {
		return p.create(ctx, &req, fingerprint[:])
	}
	return 0, err
}

func (p *createTransactionUsecase) create(
	ctx context.Context,
	req *port.CreateTransactionRequest,
	fingerprint []byte,
) (transaction.ID, error) {
	var transactionID transaction.ID
	var createdAt time.Time

	err := p.txManager.Transaction(ctx, func(txCtx context.Context) error {
		created, err := p.idempotencyWriter.CreateIdempotencyRecord(txCtx, CreateIdempotencyRecordParams{
			SenderAccountID: req.SenderAccountID,
			IdempotencyKey:  req.IdempotencyKey,
			Fingerprint:     fingerprint,
		})
		if err != nil {
			return err
		}

		if !created {
			idempotence, getErr := p.idempotencyReader.GetIdempotencyRecord(txCtx, GetIdempotencyRecordParams{
				SenderAccountID: req.SenderAccountID,
				IdempotencyKey:  req.IdempotencyKey,
			})
			if getErr != nil {
				if errors.Is(getErr, liberr.ErrNotFound) {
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

		senderAccount, receiverAccount, err := p.getAccounts(txCtx, req.SenderAccountID, req.ReceiverAccountID)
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

		transactionID, createdAt, err = p.tranWriter.CreateTransaction(txCtx, CreateTransactionRecordParams{
			Description: req.Description,
		})
		if err != nil {
			return err
		}

		entry1 := CreateEntryParams{
			TransactionID: transactionID,
			AccountID:     req.SenderAccountID,
			Direction:     senderDirection,
			Amount:        req.Amount,
			Currency:      req.Currency,
			CreatedAt:     createdAt,
		}

		entry2 := CreateEntryParams{
			TransactionID: transactionID,
			AccountID:     req.ReceiverAccountID,
			Direction:     receiverDirection,
			Amount:        req.Amount,
			Currency:      req.Currency,
			CreatedAt:     createdAt,
		}
		if bytes.Compare(req.SenderAccountID[:], req.ReceiverAccountID[:]) > 0 {
			entry1, entry2 = entry2, entry1
		}

		if _, err = p.entryWriter.CreateEntry(txCtx, entry1); err != nil {
			return err
		}

		if _, err = p.entryWriter.CreateEntry(txCtx, entry2); err != nil {
			return err
		}

		if err = p.idempotencyWriter.CompleteIdempotencyRecord(txCtx, CompleteIdempotencyRecordParams{
			SenderAccountID: req.SenderAccountID,
			IdempotencyKey:  req.IdempotencyKey,
			TransactionID:   transactionID,
		}); err != nil {
			return err
		}
		return nil
	})
	return transactionID, err
}

func (p *createTransactionUsecase) getAccounts(txCtx context.Context, senderAccountID, receiverAccountID uuid.UUID) (account.Info, account.Info, error) {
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
