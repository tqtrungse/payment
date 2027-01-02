package http

import (
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/spf13/cast"
	"github.com/stretchr/testify/require"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

// testLoader is a config.Loader backed by a map. Its getters follow the
// contract of config.Loader.
type testLoader struct {
	values map[string]any
}

func newTestLoader() testLoader {
	return testLoader{values: map[string]any{}}
}

func (l testLoader) set(key string, value any) testLoader {
	l.values[key] = value
	return l
}

func (l testLoader) IsSet(key string) bool {
	_, ok := l.values[key]
	return ok
}

func (l testLoader) GetString(key string) (string, error) {
	value, ok := l.values[key]
	if !ok {
		return "", nil
	}
	return cast.ToStringE(value)
}

func (l testLoader) GetStringTrimmedSpace(key string) (string, error) {
	value, err := l.GetString(key)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(value), nil
}

func (l testLoader) GetInt32(key string) (int32, error) {
	return getValue(l, key, cast.ToInt32E)
}

func (l testLoader) GetBool(key string) (bool, error) {
	return getValue(l, key, cast.ToBoolE)
}

func (l testLoader) GetDuration(key string) (time.Duration, error) {
	return getValue(l, key, func(value any) (time.Duration, error) {
		text, err := cast.ToStringE(value)
		if err != nil {
			return 0, err
		}
		duration, err := time.ParseDuration(strings.TrimSpace(text))
		if err != nil {
			return 0, errors.New("must be a duration with a unit, such as 5s or 1m30s")
		}
		return duration, nil
	})
}

func getValue[T any](l testLoader, key string, convert func(any) (T, error)) (T, error) {
	var zero T

	value, ok := l.values[key]
	if !ok {
		return zero, nil
	}
	if text, isString := value.(string); isString && strings.TrimSpace(text) == "" {
		return zero, fmt.Errorf("%s: value must not be empty", key)
	}

	result, err := convert(value)
	if err != nil {
		return zero, fmt.Errorf("%s: %w", key, err)
	}
	return result, nil
}

// requiredLoader sets only the required keys. The TLS keys are absent, so the
// config serves HTTP.
func requiredLoader() testLoader {
	return newTestLoader().set("HTTP_SERVER_ADDR", ":8443")
}

func TestConfigLoadDefaults(t *testing.T) {
	t.Parallel()

	got := Config{}
	require.NoError(t, got.Load(requiredLoader()))
	require.Equal(t, Config{
		Addr:              ":8443",
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       75 * time.Second,
		MaxHeaderBytes:    16384,
	}, got)
}

func TestConfigLoadRequiredFields(t *testing.T) {
	t.Parallel()

	t.Run("missing address", func(t *testing.T) {
		t.Parallel()

		got := Config{}
		err := got.Load(newTestLoader())
		require.EqualError(t, err, "HTTP_SERVER_ADDR is required")
	})

	t.Run("blank address", func(t *testing.T) {
		t.Parallel()

		got := Config{}
		err := got.Load(newTestLoader().set("HTTP_SERVER_ADDR", " "))
		require.EqualError(t, err, "HTTP_SERVER_ADDR is required")
	})

	t.Run("nil loader", func(t *testing.T) {
		t.Parallel()

		var got Config
		err := got.Load(nil)
		require.ErrorIs(t, err, liberr.ErrConfigLoaderRequired)
	})
}

func TestConfigLoadTLSFiles(t *testing.T) {
	t.Parallel()

	const pairErr = "set both HTTP_SERVER_CERT_FILE and HTTP_SERVER_KEY_FILE for HTTPS, or neither for HTTP"

	for _, tc := range []struct {
		name        string
		certFile    string
		keyFile     string
		wantTLS     bool
		wantErr     string
		wantCertKey [2]string
	}{
		{
			name:        "both files serve HTTPS",
			certFile:    " cert.pem ",
			keyFile:     " key.pem ",
			wantTLS:     true,
			wantCertKey: [2]string{"cert.pem", "key.pem"},
		},
		{
			name:     "no file serves HTTP",
			certFile: " ",
			keyFile:  "",
			wantTLS:  false,
		},
		{
			name:     "certificate without key",
			certFile: "cert.pem",
			keyFile:  " ",
			wantErr:  pairErr,
		},
		{
			name:     "key without certificate",
			certFile: "",
			keyFile:  "key.pem",
			wantErr:  pairErr,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			loader := requiredLoader().
				set("HTTP_SERVER_CERT_FILE", tc.certFile).
				set("HTTP_SERVER_KEY_FILE", tc.keyFile)

			got := Config{}
			err := got.Load(loader)
			if len(tc.wantErr) > 0 {
				require.EqualError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.wantTLS, got.TLSEnabled())
			require.Equal(t, tc.wantCertKey, [2]string{got.CertFile, got.KeyFile})
		})
	}
}

func TestConfigLoadTrustedProxies(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		value   string
		want    []string
		wantErr string
	}{
		{
			name:  "empty",
			value: " ",
			want:  nil,
		},
		{
			name:  "addresses and ranges",
			value: " 10.0.0.0/16, 192.0.2.10 ,2001:db8::/32,, ::1 ",
			want:  []string{"10.0.0.0/16", "192.0.2.10", "2001:db8::/32", "::1"},
		},
		{
			name:    "host name",
			value:   "10.0.0.0/16,lb.internal",
			wantErr: `HTTP_SERVER_TRUSTED_PROXIES: "lb.internal" is not an IP address or a CIDR range`,
		},
		{
			name:    "bad prefix length",
			value:   "10.0.0.0/33",
			wantErr: `HTTP_SERVER_TRUSTED_PROXIES: "10.0.0.0/33" is not an IP address or a CIDR range`,
		},
		{
			name:    "IPv6 zone",
			value:   "fe80::1%eth0",
			wantErr: `HTTP_SERVER_TRUSTED_PROXIES: "fe80::1%eth0" is not an IP address or a CIDR range`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			loader := requiredLoader().set("HTTP_SERVER_TRUSTED_PROXIES", tc.value)

			got := Config{}
			err := got.Load(loader)
			if len(tc.wantErr) > 0 {
				require.EqualError(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.Equal(t, tc.want, got.TrustedProxies)
		})
	}
}

func TestConfigLoadTimeouts(t *testing.T) {
	t.Parallel()

	keys := []string{
		"HTTP_READ_HEADER_TIMEOUT",
		"HTTP_READ_TIMEOUT",
		"HTTP_WRITE_TIMEOUT",
		"HTTP_IDLE_TIMEOUT",
	}
	defaults := []time.Duration{
		5 * time.Second,
		10 * time.Second,
		30 * time.Second,
		75 * time.Second,
	}

	for _, tc := range []struct {
		name  string
		value any
		want  func(def time.Duration) time.Duration
	}{
		{
			name:  "zero uses default",
			value: "0s",
			want:  func(def time.Duration) time.Duration { return def },
		},
		{
			name:  "negative disables",
			value: "-1s",
			want:  func(time.Duration) time.Duration { return -time.Second },
		},
		{
			name:  "custom",
			value: "2s",
			want:  func(time.Duration) time.Duration { return 2 * time.Second },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			loader := requiredLoader()
			for _, key := range keys {
				loader = loader.set(key, tc.value)
			}

			got := Config{}
			require.NoError(t, got.Load(loader))

			gotTimeouts := []time.Duration{
				got.ReadHeaderTimeout,
				got.ReadTimeout,
				got.WriteTimeout,
				got.IdleTimeout,
			}
			for i, def := range defaults {
				require.Equal(t, tc.want(def), gotTimeouts[i], keys[i])
			}
		})
	}
}

func TestConfigLoadMaxHeaderBytes(t *testing.T) {
	t.Parallel()

	t.Run("preserves explicit value", func(t *testing.T) {
		t.Parallel()

		got := Config{}
		require.NoError(t, got.Load(requiredLoader().set("HTTP_MAX_HEADER_BYTES", 32768)))
		require.Equal(t, 32768, got.MaxHeaderBytes)
	})

	t.Run("rejects empty value", func(t *testing.T) {
		t.Parallel()

		got := Config{}
		err := got.Load(requiredLoader().set("HTTP_MAX_HEADER_BYTES", ""))
		require.ErrorContains(t, err, "HTTP_MAX_HEADER_BYTES: value must not be empty")
	})

	t.Run("rejects wrong type", func(t *testing.T) {
		t.Parallel()

		got := Config{}
		err := got.Load(requiredLoader().set("HTTP_MAX_HEADER_BYTES", "not-a-number"))
		require.ErrorContains(t, err, "HTTP_MAX_HEADER_BYTES:")
	})
}

func TestConfigApplyDefaultKeepsNegativeTimeouts(t *testing.T) {
	t.Parallel()

	got := Config{
		ReadHeaderTimeout: -1,
		IdleTimeout:       -1,
	}
	got.applyDefault()
	require.EqualValues(t, -1, got.ReadHeaderTimeout)
	require.EqualValues(t, -1, got.IdleTimeout)
	require.Equal(t, 10*time.Second, got.ReadTimeout)
	require.Equal(t, 30*time.Second, got.WriteTimeout)
	require.Equal(t, 16384, got.MaxHeaderBytes)
}
