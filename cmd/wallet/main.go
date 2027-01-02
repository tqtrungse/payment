package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"google.golang.org/grpc"

	"github.com/tqtrungse/payment/internal/platform/config"
	libsql "github.com/tqtrungse/payment/internal/platform/database/sql"
	libgrpc "github.com/tqtrungse/payment/internal/platform/grpc"
	grpcv1 "github.com/tqtrungse/payment/internal/wallet/endpoint/grpc/v1"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore"
	usecaseaccount "github.com/tqtrungse/payment/internal/wallet/usecase/account"
)

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "wallet:", err)
		os.Exit(1)
	}
}

func run() error {
	envFlag := flag.String(
		"env",
		string(config.EnvLocal),
		fmt.Sprintf("config environment (%q or %q)", config.EnvLocal, config.EnvProd),
	)
	flag.Parse()

	env := config.Env(*envFlag)

	loader, err := config.Load("wallet", env)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger, err := newLogger(env, loader)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}
	defer func() { _ = logger.Sync() }()

	grpcConf := libgrpc.Config{}
	if err = grpcConf.Load(loader); err != nil {
		return fmt.Errorf("load gRPC config: %w", err)
	}

	dsn, err := loader.GetStringTrimmedSpace("POSTGRES_DSN")
	if err != nil {
		return fmt.Errorf("load postgres DSN: %w", err)
	}
	if dsn == "" {
		return errors.New("POSTGRES_DSN must not be empty")
	}

	dbConf := libsql.Config{}
	if err = dbConf.Load(loader); err != nil {
		return fmt.Errorf("load postgres config: %w", err)
	}

	// The first SIGINT or SIGTERM cancels the context, which starts the
	// server's graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, closeDB, err := libsql.NewPg(ctx, dsn, dbConf)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer closeDB()

	querier := datastore.NewQuerier(db)

	accountCreator := usecaseaccount.NewCreateUsecase(querier)
	accountGetter := usecaseaccount.NewGetUsecase(querier)
	accountBalanceGetter := usecaseaccount.NewGetAccountBalanceUsecase(querier)

	server := grpcv1.NewServer(grpcConf, logger, accountCreator, accountGetter, accountBalanceGetter)

	logger.Info("wallet service starting", zap.String("grpc_ip", grpcConf.IP), zap.Int32("grpc_port", grpcConf.Port))
	if err = server.Run(ctx); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return fmt.Errorf("run gRPC server: %w", err)
	}
	logger.Info("wallet service stopped")
	return nil
}

func newLogger(env config.Env, loader config.Loader) (*zap.Logger, error) {
	var zapConf zap.Config
	switch env {
	case config.EnvLocal:
		zapConf = zap.NewDevelopmentConfig()
	case config.EnvProd:
		zapConf = zap.NewProductionConfig()
	default:
		return nil, fmt.Errorf("unsupported config environment %q", env)
	}

	// Use the same field names and encodings in every environment so that log
	// pipelines can query the logs of local and production in the same way.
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
