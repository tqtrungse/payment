package config

import "time"

// Loader reads the settings of a service.
//
// A getter gives the zero value of its type and no error if the key is absent.
// It gives an error if the key is present but the value has the wrong type.
// A getter of a type other than string gives an error for a present empty value.
// IsSet tells an absent key from a key with an explicit zero value.
type Loader interface {
	// IsSet distinguishes an absent key from an explicitly configured zero value.
	IsSet(key string) bool

	GetString(key string) (string, error)

	// GetStringTrimmedSpace returns the value of key without the surrounding space.
	GetStringTrimmedSpace(key string) (string, error)

	GetInt32(key string) (int32, error)

	GetBool(key string) (bool, error)

	// GetDuration returns the value of key as a duration. The value must have
	// a unit, such as 5s or 1m30s. The value 0 is also valid.
	GetDuration(key string) (time.Duration, error)
}
