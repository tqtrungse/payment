// Package logging builds the logger of a service.
package logging

import (
	"fmt"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/tqtrungse/payment/internal/platform/config"
	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

// New builds the logger of a service from env and the optional LOG_LEVEL key.
// Local uses the development defaults (debug level, console output) and prod
// uses the production defaults (info level, JSON output).
//
// Both environments use the same field names and encodings so that log
// pipelines can query the logs of local and production in the same way.
func New(env config.Env, loader config.Loader) (*zap.Logger, error) {
	if loader == nil {
		return nil, liberr.ErrConfigLoaderRequired
	}

	var zapConf zap.Config
	switch env {
	case config.EnvLocal:
		zapConf = zap.NewDevelopmentConfig()
	case config.EnvProd:
		zapConf = zap.NewProductionConfig()
	default:
		return nil, fmt.Errorf("unsupported config environment %q", env)
	}

	zapConf.EncoderConfig.TimeKey = "timestamp"
	zapConf.EncoderConfig.LevelKey = "level"
	zapConf.EncoderConfig.NameKey = "logger"
	zapConf.EncoderConfig.CallerKey = "caller"
	zapConf.EncoderConfig.MessageKey = "message"
	zapConf.EncoderConfig.StacktraceKey = "stacktrace"
	zapConf.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	zapConf.EncoderConfig.EncodeLevel = zapcore.LowercaseLevelEncoder

	// LOG_LEVEL is optional; when absent, keep the default level of the
	// environment (debug for local, info for prod).
	level, err := loader.GetStringTrimmedSpace("LOG_LEVEL")
	if err != nil {
		return nil, fmt.Errorf("load LOG_LEVEL: %w", err)
	}
	if level != "" {
		if err = zapConf.Level.UnmarshalText([]byte(level)); err != nil {
			return nil, fmt.Errorf("LOG_LEVEL: %w", err)
		}
	}

	return zapConf.Build()
}
