package ledger

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/google/uuid"
	httpledger "github.com/tqtrungse/payment/internal/wallet/endpoint/http/ledger"

	libsql "github.com/tqtrungse/payment/internal/platform/database/sql"
	"github.com/tqtrungse/payment/internal/wallet/domain/account"
	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/domain/transaction"
)

type CreateTransactionUsecase struct {
	db          *sql.DB
	tranWriter  TransactionWriter
	entryWriter EntryWriter
	accReader   AccountReader
}

func NewCreateTransactionUsecase(
	db *sql.DB,
	tranWriter TransactionWriter,
	entryWriter EntryWriter,
	accReader AccountReader,
) *CreateTransactionUsecase {
	return &CreateTransactionUsecase{
		db:          db,
		tranWriter:  tranWriter,
		entryWriter: entryWriter,
		accReader:   accReader,
	}
}

func (p *CreateTransactionUsecase) Create(ctx context.Context, in httpledger.CreateTransactionParams) (transaction.ID, error) {
	tranID, err := p.create(ctx, &in)
	if err == nil {
		return tranID, nil
	}
	if errors.Is(err, ErrTransactionDuplicatedPrimaryKey) || errors.Is(err, ErrEntryDuplicatedPrimaryKey) {
		return p.create(ctx, &in)
	}
	return 0, err
}

func (p *CreateTransactionUsecase) create(ctx context.Context, in *httpledger.CreateTransactionParams) (transaction.ID, error) {
	var tranID transaction.ID
	var createdAt time.Time

	err := libsql.Transaction(ctx, p.db, func(txCtx context.Context) error {
		senderAccount, receiverAccount, err := p.getAccounts(txCtx, in.SenderAccountID, in.ReceiverAccountID)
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

		tranID, createdAt, err = p.tranWriter.CreateTransaction(txCtx, CreateTransactionParams{
			Description: in.Description,
		})
		if err != nil {
			return err
		}

		entry1 := CreateEntryParams{
			TransactionID: tranID,
			AccountID:     in.SenderAccountID,
			Direction:     senderDirection,
			Amount:        in.Amount,
			Currency:      in.Currency,
			CreatedAt:     createdAt,
		}
		entry2 := CreateEntryParams{
			TransactionID: tranID,
			AccountID:     in.ReceiverAccountID,
			Direction:     receiverDirection,
			Amount:        in.Amount,
			Currency:      in.Currency,
			CreatedAt:     createdAt,
		}

		if bytes.Compare(entry1.AccountID[:], entry2.AccountID[:]) > 0 {
			entry1, entry2 = entry2, entry1
		}

		_, err = p.entryWriter.CreateEntry(txCtx, entry1)
		if err == nil {
			_, err = p.entryWriter.CreateEntry(txCtx, entry2)
		}
		return err
	})
	return tranID, err
}

func (p *CreateTransactionUsecase) getAccounts(txCtx context.Context, senderAccountID, receiverAccountID uuid.UUID) (account.Info, account.Info, error) {
	accounts, err := p.accReader.BatchGetAccounts(txCtx, []uuid.UUID{senderAccountID, receiverAccountID})
	if err != nil {
		return account.Info{}, account.Info{}, err
	}

	senderAccount, ok := accounts[senderAccountID]
	if !ok {
		return account.Info{}, account.Info{}, ErrAccountNotFound
	}

	receiverAccount, ok := accounts[receiverAccountID]
	if !ok {
		return account.Info{}, account.Info{}, ErrAccountNotFound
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
		return direction.Types.Unspecified, ErrNormalBalanceInvalid
	}
}
