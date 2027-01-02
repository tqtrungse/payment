package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cast"
	"github.com/spf13/viper"
)

// Load reads the config file of the service and the environment.
//
// Load searches the environment file in two folders. The first folder is the
// working directory. The second folder is the folder of the executable. Load
// uses the first file that it finds. serviceName appears in the errors only.
func Load(serviceName string, env Env) (Loader, error) {
	path, err := findPath(serviceName, env)
	if err != nil {
		return nil, err
	}
	return defaultLoader(path)
}

func defaultLoader(path string) (Loader, error) {
	v := viper.New()
	v.AutomaticEnv()
	if len(path) == 0 {
		return newViperLoader(v), nil
	}

	// SetConfigFile reads the exact file at path and gets the format from its extension.
	// A search by base name selects the first match in the extension list of viper.
	// Thus, app.json replaces app.yaml when the two files are in the same folder.
	v.SetConfigFile(path)
	// Read in config file
	err := v.ReadInConfig()
	if err != nil {
		return nil, err
	}

	// Watch config dynamically
	v.WatchConfig()
	return newViperLoader(v), nil
}

func findPath(serviceName string, env Env) (string, error) {
	envFile, err := env.fileName()
	if err != nil {
		return "", err
	}

	serviceName = strings.ToLower(serviceName)
	candidates := []string{envFile}
	if executable, exeErr := os.Executable(); exeErr == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(executable), envFile))
	}

	var absPath string
	for _, candidate := range candidates {
		absPath, err = filepath.Abs(candidate)
		if err != nil {
			return "", err
		}
		if _, err = os.Stat(absPath); err == nil {
			return absPath, nil
		}
		if !errors.Is(err, os.ErrNotExist) {
			return "", fmt.Errorf("inspect %s config %q: %w", serviceName, absPath, err)
		}
	}
	return "", fmt.Errorf(
		"%s config not found; provide %s in the working directory or next to the executable",
		serviceName,
		envFile,
	)
}

// viperLoader is a Loader that reads a viper.Viper.
type viperLoader struct {
	v *viper.Viper
}

// newViperLoader gives a Loader that reads v. A nil v gives an empty source.
func newViperLoader(v *viper.Viper) Loader {
	if v == nil {
		v = viper.New()
	}
	return viperLoader{v: v}
}

func (p viperLoader) IsSet(key string) bool {
	return p.v.IsSet(key)
}

func (p viperLoader) GetString(key string) (string, error) {
	value := p.v.Get(key)
	if value == nil {
		return "", nil
	}

	result, err := cast.ToStringE(value)
	if err != nil {
		return "", fmt.Errorf("%s: %w", key, err)
	}
	return result, nil
}

func (p viperLoader) GetStringTrimmedSpace(key string) (string, error) {
	value, err := p.GetString(key)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(value), nil
}

func (p viperLoader) GetInt32(key string) (int32, error) {
	return getValue(p.v, key, cast.ToInt32E)
}

func (p viperLoader) GetBool(key string) (bool, error) {
	return getValue(p.v, key, cast.ToBoolE)
}

func (p viperLoader) GetDuration(key string) (time.Duration, error) {
	return getValue(p.v, key, toDuration)
}

// toDuration parses a duration that has a unit. time.ParseDuration accepts 0
// without a unit, and rejects each other number that has no unit.
func toDuration(value any) (time.Duration, error) {
	text, err := cast.ToStringE(value)
	if err != nil {
		return 0, err
	}

	duration, err := time.ParseDuration(strings.TrimSpace(text))
	if err != nil {
		return 0, errors.New("must be a duration with a unit, such as 5s or 1m30s")
	}
	return duration, nil
}

// getValue converts the value of key to T. An absent key gives the zero value
// and no error, because IsSet tells absence. A present empty string is an
// error, because a setting of a type other than string cannot be empty. An
// error names the key.
func getValue[T any](v *viper.Viper, key string, convert func(any) (T, error)) (T, error) {
	var zero T

	value := v.Get(key)
	if value == nil {
		return zero, nil
	}
	if text, ok := value.(string); ok && strings.TrimSpace(text) == "" {
		return zero, fmt.Errorf("%s: value must not be empty", key)
	}

	result, err := convert(value)
	if err != nil {
		return zero, fmt.Errorf("%s: %w", key, err)
	}
	return result, nil
}
