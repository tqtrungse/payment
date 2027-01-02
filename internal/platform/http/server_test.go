package http

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"net"
	nethttp "net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

func TestNewServerDefaults(t *testing.T) {
	server := newTestServer(t)

	require.Equal(t, defaultReadHeaderTimeout, server.httpServer.ReadHeaderTimeout)
	require.Equal(t, defaultReadTimeout, server.httpServer.ReadTimeout)
	require.Equal(t, defaultWriteTimeout, server.httpServer.WriteTimeout)
	require.Equal(t, defaultIdleTimeout, server.httpServer.IdleTimeout)
	require.Equal(t, defaultMaxHeaderBytes, server.httpServer.MaxHeaderBytes)
	require.Equal(t, "127.0.0.1:0", server.httpServer.Addr)

	handler, exists := server.httpServer.Handler.(*gin.Engine)
	require.True(t, exists)
	require.Same(t, server.engine, handler)
}

func TestNewServerRejectsInvalidConfig(t *testing.T) {
	for _, test := range []struct {
		name   string
		config Config
	}{
		{
			name: "missing address",
			config: Config{
				CertFile: "cert.pem",
				KeyFile:  "key.pem",
			},
		},
		{
			name: "missing certificate",
			config: Config{
				Addr:    "127.0.0.1:0",
				KeyFile: "key.pem",
			},
		},
		{
			name: "missing key",
			config: Config{
				Addr:     "127.0.0.1:0",
				CertFile: "cert.pem",
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			_, err := NewServer(test.config, zap.NewNop())
			require.Error(t, err)
		})
	}
}

func TestNewServerRequiresLogger(t *testing.T) {
	_, err := NewServer(testServerConfig(), nil)
	require.ErrorIs(t, err, liberr.ErrLoggerRequired)
}

func TestNewServerRejectsNilRoute(t *testing.T) {
	_, err := NewServer(testServerConfig(), zap.NewNop(), &stubMounter{}, nil)
	require.ErrorIs(t, err, liberr.ErrHttpRouteRequired)
}

func TestServerRunRequiresCertificate(t *testing.T) {
	server, err := buildServer(Config{
		Addr:     "127.0.0.1:0",
		CertFile: "cert.pem",
		KeyFile:  "key.pem",
	}, zap.NewNop())
	require.NoError(t, err)

	err = server.Run()
	require.Error(t, err)
	require.ErrorContains(t, err, "serve 127.0.0.1:0")
}

// TestServerServes checks both transports of serve: HTTPS with a certificate,
// and HTTP without one for a load balancer that ends TLS.
func TestServerServes(t *testing.T) {
	certFile, keyFile := writeTestCertificate(t)

	for _, tc := range []struct {
		name     string
		certFile string
		keyFile  string
		scheme   string
	}{
		{
			name:     "HTTPS with a certificate",
			certFile: certFile,
			keyFile:  keyFile,
			scheme:   "https",
		},
		{
			name:   "HTTP without a certificate",
			scheme: "http",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server, err := buildServer(
				Config{
					Addr:     "127.0.0.1:0",
					CertFile: tc.certFile,
					KeyFile:  tc.keyFile,
				},
				zap.NewNop(),
			)
			require.NoError(t, err)

			listener, err := net.Listen("tcp", "127.0.0.1:0")
			require.NoError(t, err)

			serveResult := make(chan error, 1)
			go func() {
				serveResult <- server.serve(listener)
			}()

			client := &nethttp.Client{
				Transport: &nethttp.Transport{
					TLSClientConfig: &tls.Config{
						// The test certificate is self-signed.
						InsecureSkipVerify: true,
					},
				},
			}

			response, err := client.Get(tc.scheme + "://" + listener.Addr().String() + "/healthz")
			require.NoError(t, err)
			require.Equal(t, nethttp.StatusNoContent, response.StatusCode)
			require.NoError(t, response.Body.Close())

			err = server.Shutdown(context.Background())
			require.NoError(t, err)

			// serve gives nil after Shutdown, as Run does.
			require.NoError(t, <-serveResult)
		})
	}
}

func TestRequestLoggerWritesEntry(t *testing.T) {
	logger, recorded := newObservedLogger()
	server, err := buildServer(testServerConfig(), logger)
	require.NoError(t, err)
	server.APIGroup().GET("/ping", func(c *gin.Context) {
		c.Status(nethttp.StatusNoContent)
	})

	request := httptest.NewRequest(nethttp.MethodGet, "/api/ping", nil)
	recorder := httptest.NewRecorder()
	server.engine.ServeHTTP(recorder, request)

	require.Equal(t, nethttp.StatusNoContent, recorder.Code)

	entries := recorded.FilterMessage("http request").All()
	require.Len(t, entries, 1)
	fields := entries[0].ContextMap()
	require.Equal(t, "GET", fields["method"])
	require.Equal(t, "/api/ping", fields["route"])
	require.Equal(t, int64(nethttp.StatusNoContent), fields["status"])
	require.Equal(t, int64(0), fields["errors"])
	require.Contains(t, fields, "latency")
	require.Contains(t, fields, "client_ip")
}

func TestRecoverPanicWritesEntry(t *testing.T) {
	logger, recorded := newObservedLogger()
	server, err := buildServer(testServerConfig(), logger)
	require.NoError(t, err)
	server.APIGroup().GET("/panic", func(c *gin.Context) {
		panic("boom")
	})

	request := httptest.NewRequest(nethttp.MethodGet, "/api/panic", nil)
	recorder := httptest.NewRecorder()
	server.engine.ServeHTTP(recorder, request)

	require.Equal(t, nethttp.StatusInternalServerError, recorder.Code)
	require.JSONEq(t, `{"error":"internal_error"}`, recorder.Body.String())

	entries := recorded.FilterMessage("panic").All()
	require.Len(t, entries, 1)
	fields := entries[0].ContextMap()
	require.Equal(t, "boom", fields["panic"])
	require.Contains(t, fields, "stack")
}

func TestRequestLoggerSkipsProbes(t *testing.T) {
	logger, recorded := newObservedLogger()
	server, err := buildServer(testServerConfig(), logger)
	require.NoError(t, err)

	server.PublicGroup().GET("/metadata", func(c *gin.Context) {
		c.Status(nethttp.StatusOK)
	})

	for _, target := range []string{healthzPath, readyzPath, "/metadata", "/missing"} {
		request := httptest.NewRequest(nethttp.MethodGet, target, nil)
		server.engine.ServeHTTP(httptest.NewRecorder(), request)
	}

	type entry struct {
		route  string
		status int
	}
	var entries []entry
	for _, logged := range recorded.FilterMessage("http request").All() {
		fields := logged.ContextMap()
		route, _ := fields["route"].(string)
		status, _ := fields["status"].(int64)
		entries = append(entries, entry{route: route, status: int(status)})
	}

	// An unmatched request has an empty route. The logger still writes an
	// entry for it.
	require.Equal(t, []entry{
		{route: "/metadata", status: nethttp.StatusOK},
		{route: "", status: nethttp.StatusNotFound},
	}, entries)
}

func TestServerReady(t *testing.T) {
	require.True(t, newTestServer(t).Ready())
}

func TestHealthEndpoints(t *testing.T) {
	server := newTestServer(t)

	for _, test := range []struct {
		name       string
		path       string
		wantStatus int
	}{
		{
			name:       "health",
			path:       "/healthz",
			wantStatus: nethttp.StatusNoContent,
		},
		{
			name:       "ready",
			path:       "/readyz",
			wantStatus: nethttp.StatusNoContent,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(nethttp.MethodGet, test.path, nil)
			recorder := httptest.NewRecorder()
			server.engine.ServeHTTP(recorder, request)

			require.Equal(t, test.wantStatus, recorder.Code)
		})
	}
}

func TestServerDoesNotTrustProxyHeaders(t *testing.T) {
	server := newTestServer(t)

	server.PublicGroup().GET("/client-ip", func(c *gin.Context) {
		c.String(nethttp.StatusOK, c.ClientIP())
	})

	request := httptest.NewRequest(nethttp.MethodGet, "/client-ip", nil)
	request.RemoteAddr = "192.0.2.10:1234"
	request.Header.Set("X-Forwarded-For", "203.0.113.7")
	recorder := httptest.NewRecorder()
	server.engine.ServeHTTP(recorder, request)

	require.Equal(t, "192.0.2.10", recorder.Body.String())
}

func TestServerTrustsConfiguredProxies(t *testing.T) {
	for _, tc := range []struct {
		name           string
		remoteAddr     string
		forwardedFor   string
		wantClientIP   string
		trustedProxies []string
	}{
		{
			name:           "request through a trusted proxy",
			remoteAddr:     "10.0.1.5:1234",
			forwardedFor:   "203.0.113.7",
			wantClientIP:   "203.0.113.7",
			trustedProxies: []string{"10.0.0.0/16"},
		},
		{
			// A load balancer appends the IP of its peer. The last address that
			// is not a trusted proxy is the client.
			name:           "header from the client before the proxy",
			remoteAddr:     "10.0.1.5:1234",
			forwardedFor:   "198.51.100.1, 203.0.113.7",
			wantClientIP:   "203.0.113.7",
			trustedProxies: []string{"10.0.0.0/16"},
		},
		{
			name:           "peer that is not a trusted proxy",
			remoteAddr:     "192.0.2.10:1234",
			forwardedFor:   "203.0.113.7",
			wantClientIP:   "192.0.2.10",
			trustedProxies: []string{"10.0.0.0/16"},
		},
		{
			name:           "single trusted address",
			remoteAddr:     "10.0.1.5:1234",
			forwardedFor:   "203.0.113.7",
			wantClientIP:   "203.0.113.7",
			trustedProxies: []string{"10.0.1.5"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			config := testServerConfig()
			config.TrustedProxies = tc.trustedProxies
			server := newTestServerWithConfig(t, config)
			server.PublicGroup().GET("/client-ip", func(c *gin.Context) {
				c.String(nethttp.StatusOK, c.ClientIP())
			})

			request := httptest.NewRequest(nethttp.MethodGet, "/client-ip", nil)
			request.RemoteAddr = tc.remoteAddr
			request.Header.Set("X-Forwarded-For", tc.forwardedFor)
			recorder := httptest.NewRecorder()
			server.engine.ServeHTTP(recorder, request)

			require.Equal(t, tc.wantClientIP, recorder.Body.String())
		})
	}
}

// stubMounter is a Mounter that mounts one route and counts its calls.
type stubMounter struct {
	mounts int
	group  *gin.RouterGroup
}

func (m *stubMounter) Mount(group *gin.RouterGroup) {
	m.mounts++
	m.group = group
	group.GET("/stub", func(c *gin.Context) {
		c.String(nethttp.StatusOK, "ok")
	})
}

func TestServerMountsRoutes(t *testing.T) {
	route := &stubMounter{}
	server, err := NewServer(testServerConfig(), zap.NewNop(), route)
	require.NoError(t, err)
	require.Equal(t, 1, route.mounts, "the server must mount each route one time")
	require.Same(t, server.APIGroup(), route.group)

	recorder := httptest.NewRecorder()
	server.engine.ServeHTTP(recorder, httptest.NewRequest(nethttp.MethodGet, "/api/stub", nil))
	require.Equal(t, nethttp.StatusOK, recorder.Code)
	require.Equal(t, "ok", recorder.Body.String())
}

func TestPublicGroupServesWithoutAPIPrefix(t *testing.T) {
	server := newTestServer(t)
	server.PublicGroup().GET("/metadata", func(c *gin.Context) {
		c.String(nethttp.StatusOK, "meta")
	})

	recorder := httptest.NewRecorder()
	server.engine.ServeHTTP(recorder, httptest.NewRequest(nethttp.MethodGet, "/metadata", nil))
	require.Equal(t, nethttp.StatusOK, recorder.Code)
	require.Equal(t, "meta", recorder.Body.String())
}

func testServerConfig() Config {
	return Config{
		Addr: "127.0.0.1:0",
	}
}

func newObservedLogger() (*zap.Logger, *observer.ObservedLogs) {
	core, recorded := observer.New(zap.DebugLevel)
	return zap.New(core), recorded
}

func newTestServer(t *testing.T) *Server {
	t.Helper()
	return newTestServerWithConfig(t, testServerConfig())
}

func newTestServerWithConfig(t *testing.T, config Config) *Server {
	t.Helper()

	server, err := NewServer(config, zap.NewNop())
	require.NoError(t, err)
	return server
}

func writeTestCertificate(t *testing.T) (string, string) {
	t.Helper()

	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)

	template := x509.Certificate{
		SerialNumber: big.NewInt(1),
		NotBefore:    time.Now().Add(-time.Minute),
		NotAfter:     time.Now().Add(time.Hour),
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}

	certificateDER, err := x509.CreateCertificate(rand.Reader, &template, &template, &privateKey.PublicKey, privateKey)
	require.NoError(t, err)

	privateKeyDER, err := x509.MarshalECPrivateKey(privateKey)
	require.NoError(t, err)

	directory := t.TempDir()
	certFile := filepath.Join(directory, "cert.pem")
	keyFile := filepath.Join(directory, "key.pem")

	certificatePEM := pem.EncodeToMemory(&pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certificateDER,
	})
	require.NoError(t, os.WriteFile(certFile, certificatePEM, 0o600))

	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: privateKeyDER,
	})
	require.NoError(t, os.WriteFile(keyFile, privateKeyPEM, 0o600))

	return certFile, keyFile
}
