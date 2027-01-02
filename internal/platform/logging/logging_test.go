package logging_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/tqtrungse/payment/internal/platform/config"
	liberr "github.com/tqtrungse/payment/internal/platform/error"
	"github.com/tqtrungse/payment/internal/platform/logging"
)

type testLoader map[string]string

func (l testLoader) IsSet(key string) bool {
	_, ok := l[key]
	return ok
}

func (l testLoader) GetString(key string) (string, error) {
	return l[key], nil
}

func (l testLoader) GetStringTrimmedSpace(key string) (string, error) {
	return l[key], nil
}

func (l testLoader) GetInt32(string) (int32, error) {
	return 0, nil
}

func (l testLoader) GetBool(string) (bool, error) {
	return false, nil
}

func (l testLoader) GetDuration(string) (time.Duration, error) {
	return 0, nil
}

func TestNew(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name      string
		env       config.Env
		level     string
		wantDebug bool
		wantInfo  bool
	}{
		{
			name:      "local defaults to debug",
			env:       config.EnvLocal,
			wantDebug: true,
			wantInfo:  true,
		},
		{
			name:      "prod defaults to info",
			env:       config.EnvProd,
			wantDebug: false,
			wantInfo:  true,
		},
		{
			name:      "LOG_LEVEL overrides local default",
			env:       config.EnvLocal,
			level:     "error",
			wantDebug: false,
			wantInfo:  false,
		},
		{
			name:      "LOG_LEVEL enables debug in prod",
			env:       config.EnvProd,
			level:     "debug",
			wantDebug: true,
			wantInfo:  true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			loader := testLoader{}
			if test.level != "" {
				loader["LOG_LEVEL"] = test.level
			}

			logger, err := logging.New(test.env, loader)
			require.NoError(t, err)
			t.Cleanup(func() { _ = logger.Sync() })

			require.Equal(t, test.wantDebug, logger.Check(zap.DebugLevel, "debug") != nil)
			require.Equal(t, test.wantInfo, logger.Check(zap.InfoLevel, "info") != nil)
		})
	}
}

func TestNewErrors(t *testing.T) {
	t.Parallel()

	t.Run("nil loader", func(t *testing.T) {
		t.Parallel()

		_, err := logging.New(config.EnvLocal, nil)
		require.ErrorIs(t, err, liberr.ErrConfigLoaderRequired)
	})

	t.Run("unknown environment", func(t *testing.T) {
		t.Parallel()

		_, err := logging.New("staging", testLoader{})
		require.ErrorContains(t, err, "unsupported config environment")
	})

	t.Run("invalid LOG_LEVEL", func(t *testing.T) {
		t.Parallel()

		_, err := logging.New(config.EnvLocal, testLoader{"LOG_LEVEL": "loud"})
		require.ErrorContains(t, err, "LOG_LEVEL")
	})
}
