package v1

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"go.uber.org/zap"
	"google.golang.org/grpc"

	libgrpc "github.com/tqtrungse/payment/internal/platform/grpc"
	"github.com/tqtrungse/payment/internal/wallet/usecase/port"
	walletv1 "github.com/tqtrungse/payment/proto/wallet/v1"
)

// Server runs the wallet gRPC endpoint.
type Server struct {
	walletv1.UnimplementedWalletServiceServer
	libgrpc.Server
	config               libgrpc.Config
	logger               *zap.Logger
	accountCreator       port.AccountCreator
	accountGetter        port.AccountGetter
	accountBalanceGetter port.AccountBalanceGetter
}

// NewServer returns a wallet gRPC server with the given configuration and
// service implementation.
func NewServer(
	config libgrpc.Config,
	logger *zap.Logger,
	accountCreator port.AccountCreator,
	accountGetter port.AccountGetter,
	accountBalance port.AccountBalanceGetter,
) *Server {
	return &Server{
		config:               config,
		logger:               logger,
		accountCreator:       accountCreator,
		accountGetter:        accountGetter,
		accountBalanceGetter: accountBalance,
	}
}

// Run listens on the configured address and serves the wallet gRPC service
// until the context is canceled or the server stops.
func (p *Server) Run(ctx context.Context) error {
	address := net.JoinHostPort(p.config.IP, strconv.Itoa(int(p.config.Port)))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		return fmt.Errorf("listen gRPC %s: %w", address, err)
	}

	return p.Start(
		ctx,
		p.logger,
		listener,
		p.config.EnableReflection,
		func(server *grpc.Server) error {
			walletv1.RegisterWalletServiceServer(server, p)
			return nil
		},
		nil,
		libgrpc.UnaryInterceptors(p.logger),
		nil,
	)
}
