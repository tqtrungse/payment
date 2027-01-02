package http

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

const (
	healthzPath = "/healthz"
	readyzPath  = "/readyz"
)

// probeRoutes are the routes that the access log skips. A probe runs every few
// seconds on each pod. An access log entry for each probe hides the real
// requests and fills the log queue.
var probeRoutes = map[string]struct{}{
	healthzPath: {},
	readyzPath:  {},
}

// Mounter registers the routes of one group of API on a router group. A
// handler implements it. The server calls Mount one time with the /api group.
type Mounter interface {
	Mount(group *gin.RouterGroup)
}

// Server serves an HTTP API with a gin router. It serves HTTPS when the config
// has a certificate, and HTTP behind a load balancer that ends TLS when the
// config has none.
type Server struct {
	engine     *gin.Engine
	httpServer *http.Server
	logger     *zap.Logger
	public     *gin.RouterGroup
	api        *gin.RouterGroup
	certFile   string
	keyFile    string
}

// NewServer makes a Server from config and mounts each route on the /api
// group. NewServer returns an error if a required config field is empty, if
// the logger is nil, or if a route is nil.
func NewServer(config Config, logger *zap.Logger, routes ...Mounter) (*Server, error) {
	err := config.validate()
	if err != nil {
		return nil, err
	}
	if logger == nil {
		return nil, liberr.ErrLoggerRequired
	}
	for _, route := range routes {
		if route == nil {
			return nil, liberr.ErrHttpRouteRequired
		}
	}

	return buildServer(config, logger, routes...)
}

// buildServer makes a Server with a valid config. buildServer puts the default
// value in each timeout that is zero. The logger and each route must not be
// nil.
func buildServer(config Config, logger *zap.Logger, routes ...Mounter) (*Server, error) {
	config.applyDefault()

	// The default gin mode writes each route to the log. Use the release mode
	// unless the GIN_MODE environment variable selects a mode.
	if os.Getenv(gin.EnvGinMode) == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	s := &Server{
		engine:   gin.New(),
		logger:   logger,
		certFile: config.CertFile,
		keyFile:  config.KeyFile,
	}

	// Trust the forwarding headers only from the proxies of the config. With
	// an empty list, gin trusts no proxy, and the client IP is the IP of the
	// TCP peer, so a client cannot send a false client IP.
	err := s.engine.SetTrustedProxies(config.TrustedProxies)
	if err != nil {
		return nil, fmt.Errorf("set trusted proxies: %w", err)
	}

	s.engine.Use(s.recoverPanic())
	s.engine.Use(s.requestLogger(probeRoutes))
	s.engine.Use(func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Next()
	})
	// The /healthz route reports liveness. The /readyz route reports readiness.
	// The /readyz route returns 503 until Ready returns true.
	s.public = s.engine.Group("")
	s.public.GET(healthzPath, func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	s.public.GET(readyzPath, func(c *gin.Context) {
		if !s.Ready() {
			c.Status(http.StatusServiceUnavailable)
			return
		}
		c.Status(http.StatusNoContent)
	})
	// The /api group has no authentication yet. Do not expose the server
	// outside the cluster until an authentication middleware is added here.
	// TODO: add the authentication middleware to s.api.
	s.api = s.engine.Group("/api")
	for _, route := range routes {
		route.Mount(s.api)
	}

	s.httpServer = &http.Server{
		Addr:              config.Addr,
		Handler:           s.engine,
		ReadHeaderTimeout: config.ReadHeaderTimeout,
		ReadTimeout:       config.ReadTimeout,
		WriteTimeout:      config.WriteTimeout,
		IdleTimeout:       config.IdleTimeout,
		MaxHeaderBytes:    config.MaxHeaderBytes,
	}

	return s, nil
}

// APIGroup gives the router group with the /api prefix. Register each API
// route before Run.
func (s *Server) APIGroup() *gin.RouterGroup {
	return s.api
}

// PublicGroup gives the router group without the /api prefix. Use it only for
// public metadata. The server already registers GET /healthz and GET /readyz
// on this group. Do not register these paths again: gin panics on a duplicate
// route. The access log skips these two routes.
func (s *Server) PublicGroup() *gin.RouterGroup {
	return s.public
}

// Ready reports whether the server can serve traffic.
// TODO: report whether the dependencies of the service, such as the wallet
// gRPC connection, are ready.
func (s *Server) Ready() bool {
	return true
}

// Run listens on Config.Addr and serves HTTPS, or HTTP when the config has no
// certificate. Run returns nil after Shutdown. Run returns an error if the
// server cannot listen on the address or cannot load the certificate.
func (s *Server) Run() error {
	listener, err := net.Listen("tcp", s.httpServer.Addr)
	if err != nil {
		return fmt.Errorf("serve %s: %w", s.httpServer.Addr, err)
	}
	// Serve closes the listener when it returns. ServeTLS does not close it
	// when the certificate does not load.
	defer func() { _ = listener.Close() }()
	return s.serve(listener)
}

// serve serves HTTPS on listener when the config has a certificate, and HTTP
// when it has none. serve returns nil after Shutdown.
func (s *Server) serve(listener net.Listener) error {
	var err error
	if len(s.certFile) == 0 {
		err = s.httpServer.Serve(listener)
	} else {
		err = s.httpServer.ServeTLS(listener, s.certFile, s.keyFile)
	}
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve %s: %w", s.httpServer.Addr, err)
	}
	return nil
}

// Shutdown stops the server and waits for each active request. Shutdown
// returns the error of ctx when ctx ends before the wait. It then closes each
// connection at once.
func (s *Server) Shutdown(ctx context.Context) error {
	err := s.httpServer.Shutdown(ctx)
	if err != nil {
		return errors.Join(fmt.Errorf("shutdown: %w", err), s.httpServer.Close())
	}
	return nil
}

// requestLogger writes one access log entry after each request. It skips a
// request whose route is in skipRoutes. The route is the gin route pattern,
// not the request path. The entry does not contain the query string or an
// authorization header.
func (s *Server) requestLogger(skipRoutes map[string]struct{}) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		if _, skip := skipRoutes[c.FullPath()]; skip {
			return
		}
		s.logger.Info(
			"http request",
			zap.String("method", c.Request.Method),
			zap.String("route", c.FullPath()),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("client_ip", c.ClientIP()),
			zap.Int("errors", len(c.Errors)),
		)
	}
}

// recoverPanic logs each panic and returns a 500 response. The logger receives
// the stack, not stderr.
func (s *Server) recoverPanic() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(io.Discard, func(c *gin.Context, recovered any) {
		s.logger.Error(
			"panic",
			zap.Any("panic", recovered),
			zap.ByteString("stack", debug.Stack()),
		)
		c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
			"error": "internal_error",
		})
	})
}
