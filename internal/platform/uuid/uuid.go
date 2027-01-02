// Package uuid parses the UUID keys that the services exchange.
package uuid

import (
	"fmt"

	guuid "github.com/google/uuid"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

// Parse parses str as a UUID v7 in the canonical lowercase layout.
//
// uuid.Parse accepts other layouts (braces, urn:uuid:, no dashes) and other
// versions. Parse rejects them: only the canonical UUIDv7 form is a key.
func Parse(str string) (guuid.UUID, error) {
	parsed, err := guuid.Parse(str)
	if err != nil {
		return guuid.UUID{}, fmt.Errorf("%w: id %q is not a UUID: %w", liberr.ErrUuidInvalid, str, err)
	}
	if len(str) != len(parsed.String()) {
		return guuid.UUID{}, fmt.Errorf("%w: id %q is not in the canonical layout", liberr.ErrUuidInvalid, str)
	}
	if parsed.Version() != 7 || parsed.Variant() != guuid.RFC4122 {
		return guuid.UUID{}, fmt.Errorf("%w: id %q is not a UUID v7", liberr.ErrUuidInvalid, str)
	}
	return parsed, nil
}
