package account

import (
	"time"

	"github.com/google/uuid"

	"github.com/tqtrungse/payment/internal/wallet/domain/direction"
)

type Info struct {
	ID            uuid.UUID      `json:"id"`
	OwnerID       *uuid.UUID     `json:"owner_id"`
	Name          string         `json:"name"`
	Currency      string         `json:"currency"`
	NormalBalance direction.Type `json:"normal_balance"`
	CreatedAt     time.Time      `json:"created_at"`
}
