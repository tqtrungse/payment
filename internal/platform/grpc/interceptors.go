package grpc

import (
	"context"
	"fmt"
	"runtime/debug"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/recovery"
	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/validator"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func UnaryInterceptors(logger *zap.Logger) []grpc.UnaryServerInterceptor {
	return []grpc.UnaryServerInterceptor{
		recovery.UnaryServerInterceptor(interceptorRecovery(logger)),
		logging.UnaryServerInterceptor(interceptorLogger(logger)),
		validator.UnaryServerInterceptor(validator.WithFailFast()),
		unaryErrorInterceptor(logger),
	}
}

func StreamInterceptors(logger *zap.Logger) []grpc.StreamServerInterceptor {
	return []grpc.StreamServerInterceptor{
		recovery.StreamServerInterceptor(interceptorRecovery(logger)),
		logging.StreamServerInterceptor(interceptorLogger(logger)),
		validator.StreamServerInterceptor(validator.WithFailFast()),
		streamErrorInterceptor(logger),
	}
}

func interceptorLogger(logger *zap.Logger) logging.LoggerFunc {
	logger = logger.WithOptions(zap.AddCallerSkip(1))

	return func(ctx context.Context, level logging.Level, msg string, fields ...any) {
		var zapLevel zapcore.Level
		switch level {
		case logging.LevelDebug:
			zapLevel = zapcore.DebugLevel
		case logging.LevelInfo:
			zapLevel = zapcore.InfoLevel
		case logging.LevelWarn:
			zapLevel = zapcore.WarnLevel
		case logging.LevelError:
			zapLevel = zapcore.ErrorLevel
		default:
			zapLevel = zapcore.InfoLevel
		}

		ce := logger.Check(zapLevel, msg)
		if ce != nil {
			ce.Write(anyToZapFields(fields)...)
		}
	}
}

func interceptorRecovery(logger *zap.Logger) recovery.Option {
	logger = logger.WithOptions(zap.AddCallerSkip(1))

	return recovery.WithRecoveryHandler(func(p any) (err error) {
		logger.Error(
			"capture panic",
			zap.Any("panic", p),
			zap.String("stack", string(debug.Stack())),
		)

		return status.Errorf(
			codes.Internal,
			"internal server error",
		)
	})
}

func unaryErrorInterceptor(logger *zap.Logger) grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req any,
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (any, error) {
		resp, err := handler(ctx, req)
		return resp, toStatus(logger, err)
	}
}

func streamErrorInterceptor(logger *zap.Logger) grpc.StreamServerInterceptor {
	return func(
		srv any,
		ss grpc.ServerStream,
		info *grpc.StreamServerInfo,
		handler grpc.StreamHandler,
	) error {
		return toStatus(logger, handler(srv, ss))
	}
}

func anyToZapFields(fields []any) []zap.Field {
	zapFields := make([]zap.Field, 0, (len(fields)+1)/2)
	for idx := 0; idx < len(fields); idx += 2 {
		key, isString := fields[idx].(string)
		if !isString {
			key = fmt.Sprint(fields[idx])
		}
		if idx+1 >= len(fields) {
			zapFields = append(zapFields, zap.Any(key, nil))
			break
		}
		zapFields = append(zapFields, zap.Any(key, fields[idx+1]))
	}
	return zapFields
}
