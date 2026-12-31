package ledger

import "errors"

var (
	ErrLedgerDuplicatedPrimaryKey = errors.New("duplicate primary key")
	ErrNormalBalanceInvalid       = errors.New("invalid account normal balance")
	ErrAccountNotFound            = errors.New("receiver account not found")
)
