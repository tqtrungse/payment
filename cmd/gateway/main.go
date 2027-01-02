package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	httpv1 "github.com/tqtrungse/payment/internal/gateway/endpoint/http/v1"
	infrawallet "github.com/tqtrungse/payment/internal/gateway/infrastructure/wallet"
	"github.com/tqtrungse/payment/internal/gateway/usecase/wallet"
	"github.com/tqtrungse/payment/internal/platform/config"
	libhttp "github.com/tqtrungse/payment/internal/platform/http"
	"github.com/tqtrungse/payment/internal/platform/logging"
	walletv1 "github.com/tqtrungse/payment/proto/wallet/v1"
)

const shutdownTimeout = 30 * time.Second

func main() {
	if err := run(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "gateway:", err)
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

	loader, err := config.Load("gateway", env)
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger, err := logging.New(env, loader)
	if err != nil {
		return fmt.Errorf("create logger: %w", err)
	}
	defer func() { _ = logger.Sync() }()

	httpConf := libhttp.Config{}
	if err = httpConf.Load(loader); err != nil {
		return fmt.Errorf("load HTTP config: %w", err)
	}

	walletAddr, err := loader.GetStringTrimmedSpace("WALLET_GRPC_ADDR")
	if err != nil {
		return fmt.Errorf("load wallet gRPC address: %w", err)
	}
	if walletAddr == "" {
		return errors.New("WALLET_GRPC_ADDR must not be empty")
	}

	// The first SIGINT or SIGTERM cancels the context, which starts the
	// server's graceful shutdown.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// The gRPC client connects on the first RPC, so a wallet that is down does
	// not stop the gateway from starting.
	conn, err := grpc.NewClient(walletAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("create wallet client: %w", err)
	}
	defer func() { _ = conn.Close() }()

	walletClient := infrawallet.NewClient(walletv1.NewWalletServiceClient(conn))

	walletCreator := wallet.NewCreateUsecase(walletClient)
	walletGetter := wallet.NewGetUsecase(walletClient)
	walletBalanceGetter := wallet.NewGetBalanceUsecase(walletClient)

	endpoint := httpv1.NewServer(logger, walletCreator, walletGetter, walletBalanceGetter)

	server, err := libhttp.NewServer(httpConf, logger, endpoint)
	if err != nil {
		return fmt.Errorf("create HTTP server: %w", err)
	}

	logger.Info(
		"gateway service starting",
		zap.String("http_addr", httpConf.Addr),
		zap.String("wallet_grpc_addr", walletAddr),
	)

	runErr := make(chan error, 1)
	go func() {
		runErr <- server.Run()
	}()

	select {
	case err = <-runErr:
		if err != nil {
			return fmt.Errorf("run HTTP server: %w", err)
		}
		return nil
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()
	if err = server.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}
	if err = <-runErr; err != nil {
		return fmt.Errorf("run HTTP server: %w", err)
	}

	logger.Info("gateway service stopped")
	return nil
}
