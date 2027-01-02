package account

import "github.com/google/uuid"

type Balance struct {
	Id       uuid.UUID
	Currency string
	Balance  int64
}
