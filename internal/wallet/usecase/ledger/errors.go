package ledger

import "errors"

var (
	ErrTransactionDuplicatedPrimaryKey = errors.New("duplicate transaction primary key")
	ErrEntryDuplicatedPrimaryKey       = errors.New("duplicate entry primary key")
	ErrNormalBalanceInvalid            = errors.New("invalid account normal balance")
	ErrAccountNotFound                 = errors.New("receiver account not found")
)
