package wallet

import (
	"time"

	"github.com/google/uuid"
)

type Info struct {
	ID        uuid.UUID
	OwnerID   string
	Currency  string
	CreatedAt time.Time
}
