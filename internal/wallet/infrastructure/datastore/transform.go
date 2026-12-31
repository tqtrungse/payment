package datastore

import (
	"errors"

	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
)

var ErrorDirectionNotFound = errors.New("direction not found")

func toEntryDirection(t direction.Type) (EntryDirection, error) {
	switch t {
	case direction.Types.Credit:
		return EntryDirectionCredit, nil

	case direction.Types.Debit:
		return EntryDirectionDebit, nil
	}
	return "", ErrorDirectionNotFound
}

func toDirectionType(t EntryDirection) direction.Type {
	switch t {
	case EntryDirectionCredit:
		return direction.Types.Credit

	case EntryDirectionDebit:
		return direction.Types.Debit
	}
	return direction.Types.Unspecified
}
