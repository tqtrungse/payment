package transform

import (
	"fmt"

	"github.com/google/uuid"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

func ToUUID(str string) (uuid.UUID, error) {
	// uuid.Parse also accepts other layouts (braces, urn:uuid:, no dashes); only the canonical one is a key.
	parsed, err := uuid.Parse(str)
	if err != nil {
		return uuid.UUID{}, err
	}
	if len(str) != len(parsed.String()) {
		return uuid.UUID{}, fmt.Errorf("%w: id %q is not in the canonical layout", liberr.ErrIdInvalid, str)
	}
	if parsed.Version() != 7 || parsed.Variant() != uuid.RFC4122 {
		return uuid.UUID{}, fmt.Errorf("%w: id %q is not a UUID v7", liberr.ErrIdInvalid, str)
	}
	return parsed, nil
}
