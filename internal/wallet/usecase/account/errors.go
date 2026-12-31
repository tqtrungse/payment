package account

import "errors"

var (
	ErrAccountNotFound          = errors.New("account not found")
	ErrInternal                 = errors.New("internal error")
	ErrPreAmountDuplicateUpdate = errors.New("pre-amount duplicate update")
)
