package wallet

import "github.com/google/uuid"

type Balance struct {
	WalletID    uuid.UUID
	AmountMinor int64
	Currency    string
}
