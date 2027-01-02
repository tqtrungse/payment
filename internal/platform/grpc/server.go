package grpc

import (
	"context"
	"net"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	"google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

type Server struct{}

func (s *Server) Start(
	ctx context.Context,
	logger *zap.Logger,
	listener net.Listener,
	enableReflection bool,
	funcRegister func(*grpc.Server) error,
	options []grpc.ServerOption,
	unaryInterceptors []grpc.UnaryServerInterceptor,
	streamInterceptors []grpc.StreamServerInterceptor,
) error {
	if logger == nil {
		return liberr.ErrLoggerRequired
	}
	if listener == nil {
		return liberr.ErrGrpcListenerRequired
	}
	if funcRegister == nil {
		return liberr.ErrGrpcFuncRegisterRequired
	}
	if len(unaryInterceptors) == 0 && len(streamInterceptors) == 0 {
		return liberr.ErrGrpcInterceptorsRequired
	}

	served := false
	defer func() {
		if !served {
			_ = listener.Close()
		}
	}()

	opts := make([]grpc.ServerOption, 0, len(options)+len(unaryInterceptors)+len(streamInterceptors))
	if len(options) > 0 {
		opts = append(opts, options...)
	}
	if len(unaryInterceptors) > 0 {
		opts = append(opts, grpc.ChainUnaryInterceptor(unaryInterceptors...))
	}
	if len(streamInterceptors) > 0 {
		opts = append(opts, grpc.ChainStreamInterceptor(streamInterceptors...))
	}

	server := grpc.NewServer(opts...)
	if enableReflection {
		reflection.Register(server)
	}

	if err := funcRegister(server); err != nil {
		return err
	}

	healthServer := health.NewServer()
	grpc_health_v1.RegisterHealthServer(server, healthServer)

	// Context handling: ensure the shutdown-waiting goroutine below is always
	// released regardless of why Start returns—even if Serve actually fails
	// (i.e., not due to ctx being canceled by the caller).
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	go func() {
		<-ctx.Done()

		logger.Info("gRPC server shutting down")

		healthServer.SetServingStatus("", grpc_health_v1.HealthCheckResponse_NOT_SERVING)
		time.Sleep(5 * time.Second) // Wait for readiness probe/LB to propagate.
		done := make(chan struct{})
		go func() {
			server.GracefulStop()
			close(done)
		}()
		select {
		case <-done:
			logger.Info("gRPC server stopped")

		case <-time.After(30 * time.Second):
			logger.Info("timeout! gRPC server force stopped")
			server.Stop() // force-close remaining streams
		}
	}()

	served = true
	logger.Info("gRPC server started")

	return server.Serve(listener)
}
