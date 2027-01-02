package v1

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tqtrungse/payment/internal/gateway/usecase/port"
	liberr "github.com/tqtrungse/payment/internal/platform/error"
	libhttp "github.com/tqtrungse/payment/internal/platform/http"
	libuuid "github.com/tqtrungse/payment/internal/platform/uuid"
)

const walletIDParam = "wallet_id"

func (p *Server) CreateWallet(c *gin.Context) {
	var req CreateWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		libhttp.RespondError(c, http.StatusBadRequest, "invalid_request", "request body must be a JSON object with a currency field")
		return
	}
	if !isCurrency(req.Currency) {
		libhttp.RespondError(c, http.StatusBadRequest, "invalid_request", liberr.ErrCurrencyInvalid.Error())
		return
	}

	id, err := p.walletCreator.Create(c.Request.Context(), port.CreateWalletRequest{
		Currency: req.Currency,
	})
	if err != nil {
		p.respondError(c, err)
		return
	}

	p.respond(c, http.StatusCreated, CreateWalletResponse{
		ID: id.String(),
	})
}

func (p *Server) GetWallet(c *gin.Context) {
	id, err := libuuid.Parse(c.Param(walletIDParam))
	if err != nil {
		libhttp.RespondError(c, http.StatusBadRequest, "invalid_request", liberr.ErrUuidInvalid.Error())
		return
	}

	wallet, err := p.walletGetter.Get(c.Request.Context(), id)
	if err != nil {
		p.respondError(c, err)
		return
	}

	p.respond(c, http.StatusOK, GetWalletResponse{
		ID:        wallet.ID.String(),
		OwnerID:   wallet.OwnerID,
		Currency:  wallet.Currency,
		CreatedAt: wallet.CreatedAt.UTC().Format(time.RFC3339Nano),
	})
}

func (p *Server) GetBalance(c *gin.Context) {
	id, err := libuuid.Parse(c.Param(walletIDParam))
	if err != nil {
		libhttp.RespondError(c, http.StatusBadRequest, "invalid_request", liberr.ErrUuidInvalid.Error())
		return
	}

	balance, err := p.walletBalanceGetter.Get(c.Request.Context(), id)
	if err != nil {
		p.respondError(c, err)
		return
	}

	p.respond(c, http.StatusOK, GetBalanceResponse{
		WalletID: balance.WalletID.String(),
		Balance: MoneyResponse{
			AmountMinor: balance.AmountMinor,
			Currency:    balance.Currency,
		},
	})
}

// isCurrency reports whether value is a 3-letter uppercase ISO 4217 code.
func isCurrency(value string) bool {
	if len(value) != 3 {
		return false
	}
	for _, ch := range value {
		if ch < 'A' || ch > 'Z' {
			return false
		}
	}
	return true
}
