package config

import "fmt"

// Env names the environment of a service. It selects the environment file
// that Load reads. A command can convert a flag value to Env, and Load rejects
// an unknown name.
type Env string

const (
	// EnvProd reads .prod.env. See Load for the folders that Load searches.
	EnvProd Env = "prod"

	// EnvLocal reads .local.env. See Load for the folders that Load searches.
	EnvLocal Env = "local"
)

// fileName gives the environment file name.
func (e Env) fileName() (string, error) {
	switch e {
	case EnvProd:
		return ".prod.env", nil

	case EnvLocal:
		return ".local.env", nil

	default:
		return "", fmt.Errorf("unknown config environment %q; use %q or %q", string(e), EnvProd, EnvLocal)
	}
}
