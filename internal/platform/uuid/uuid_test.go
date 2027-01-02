package uuid_test

import (
	"testing"

	guuid "github.com/google/uuid"
	"github.com/stretchr/testify/require"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	libuuid "github.com/tqtrungse/payment/internal/platform/uuid"
)

func TestParse(t *testing.T) {
	t.Parallel()

	const validV7 = "0190a5a0-0000-7000-8000-000000000001"

	for _, test := range []struct {
		name    string
		input   string
		want    guuid.UUID
		wantErr error
	}{
		{
			name:  "accepts a canonical lowercase UUIDv7",
			input: validV7,
			want:  guuid.MustParse(validV7),
		},
		{
			name:  "accepts a canonical uppercase UUIDv7",
			input: "0190A5A0-0000-7000-8000-000000000001",
			want:  guuid.MustParse(validV7),
		},
		{
			name:    "rejects a UUIDv4",
			input:   "11111111-1111-4111-8111-111111111111",
			wantErr: liberr.ErrUuidInvalid,
		},
		{
			name:    "rejects a UUIDv7 with braces",
			input:   "{" + validV7 + "}",
			wantErr: liberr.ErrUuidInvalid,
		},
		{
			name:    "rejects a UUIDv7 with the urn prefix",
			input:   "urn:uuid:" + validV7,
			wantErr: liberr.ErrUuidInvalid,
		},
		{
			name:    "rejects a UUIDv7 without dashes",
			input:   "0190a5a0000070008000000000000001",
			wantErr: liberr.ErrUuidInvalid,
		},
		{
			name:    "rejects a malformed string",
			input:   "not-a-uuid",
			wantErr: liberr.ErrUuidInvalid,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			got, err := libuuid.Parse(test.input)
			if test.wantErr != nil {
				require.ErrorIs(t, err, test.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, test.want, got)
		})
	}
}
