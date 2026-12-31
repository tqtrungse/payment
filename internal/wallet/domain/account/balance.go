package account

import "github.com/google/uuid"

type Balance struct {
	Id       uuid.UUID
	Name     string
	Currency string
	Balance  int64
}
