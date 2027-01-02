package ledger

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
)

// fingerprintPayload holds the request fields that identify an operation for
// idempotency. It is separate from port.CreateTransactionRequest so that a
// change to the API DTO does not change the stored fingerprints.
type fingerprintPayload struct {
	SenderAccountID   uuid.UUID `json:"sender_account_id,omitempty"`
	ReceiverAccountID uuid.UUID `json:"receiver_account_id,omitempty"`
	Description       string    `json:"description,omitempty"`
	Amount            int64     `json:"amount,omitempty"`
	Currency          string    `json:"currency,omitempty"`
}

func newFingerprintPayload(req *port.CreateTransactionRequest) fingerprintPayload {
	return fingerprintPayload{
		SenderAccountID:   req.SenderAccountID,
		ReceiverAccountID: req.ReceiverAccountID,
		Description:       req.Description,
		Amount:            req.Amount,
		Currency:          req.Currency,
	}
}

// getFingerprint returns the SHA-256 of the canonical JSON of req. The
// idempotency key is not part of the payload.
func getFingerprint(req *port.CreateTransactionRequest) ([sha256.Size]byte, error) {
	var sum [sha256.Size]byte

	payload, err := json.Marshal(newFingerprintPayload(req))
	if err != nil {
		return sum, fmt.Errorf("%w: marshal fingerprint: %w", liberr.ErrInternal, err)
	}
	return sha256.Sum256(payload), nil
}
