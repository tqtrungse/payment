package datastore

import (
	"errors"

	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore/sqlgen"
)

var ErrorDirectionNotFound = errors.New("direction not found")

func toEntryDirection(t direction.Type) (sqlgen.EntryDirection, error) {
	switch t {
	case direction.Types.Credit:
		return sqlgen.EntryDirectionCredit, nil

	case direction.Types.Debit:
		return sqlgen.EntryDirectionDebit, nil
	}
	return "", ErrorDirectionNotFound
}

func toDirectionType(t sqlgen.EntryDirection) direction.Type {
	switch t {
	case sqlgen.EntryDirectionCredit:
		return direction.Types.Credit

	case sqlgen.EntryDirectionDebit:
		return direction.Types.Debit
	}
	return direction.Types.Unspecified
}
