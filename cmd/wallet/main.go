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
	"google.golang.org/grpc"

	"github.com/tqtrungse/payment/internal/platform/config"
	libsql "github.com/tqtrungse/payment/internal/platform/database/sql"
	libgrpc "github.com/tqtrungse/payment/internal/platform/grpc"
	"github.com/tqtrungse/payment/internal/platform/logging"
	grpcv1 "github.com/tqtrungse/payment/internal/wallet/endpoint/grpc/v1"
	"github.com/tqtrungse/payment/internal/wallet/infrastructure/datastore"
	"github.com/tqtrungse/payment/internal/wallet/usecase/account"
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

	logger, err := logging.New(env, loader)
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

	accountCreator := account.NewCreateUsecase(querier)
	accountGetter := account.NewGetUsecase(querier)
	accountBalanceGetter := account.NewGetAccountBalanceUsecase(querier)

	server := grpcv1.NewServer(grpcConf, logger, accountCreator, accountGetter, accountBalanceGetter)

	logger.Info("wallet service starting", zap.String("grpc_ip", grpcConf.IP), zap.Int32("grpc_port", grpcConf.Port))
	if err = server.Run(ctx); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return fmt.Errorf("run gRPC server: %w", err)
	}
	logger.Info("wallet service stopped")
	return nil
}
