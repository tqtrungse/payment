package v1

import (
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"github.com/tqtrungse/payment/internal/gateway/usecase/port"
)

// Server serves the gateway HTTP API v1.
type Server struct {
	logger              *zap.Logger
	walletCreator       port.WalletCreator
	walletGetter        port.WalletGetter
	walletBalanceGetter port.WalletBalanceGetter
}

// NewServer returns a gateway HTTP server with the given usecases.
func NewServer(
	logger *zap.Logger,
	walletCreator port.WalletCreator,
	walletGetter port.WalletGetter,
	walletBalanceGetter port.WalletBalanceGetter,
) *Server {
	return &Server{
		logger:              logger,
		walletCreator:       walletCreator,
		walletGetter:        walletGetter,
		walletBalanceGetter: walletBalanceGetter,
	}
}

// Mount registers the v1 wallet routes on group under the /v1 prefix, so the
// server mounts them at /api/v1/wallets.
func (p *Server) Mount(group *gin.RouterGroup) {
	v1 := group.Group("/v1")
	v1.POST("/wallets", p.CreateWallet)
	v1.GET("/wallets/:wallet_id", p.GetWallet)
	v1.GET("/wallets/:wallet_id/balance", p.GetBalance)
}
