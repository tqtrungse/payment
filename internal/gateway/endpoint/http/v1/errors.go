package v1

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
	"github.com/mailru/easyjson"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
	libhttp "github.com/tqtrungse/payment/internal/platform/http"
)

// respond writes v with status. A write error is logged unless the client
// left. When the encoding fails, RespondSuccess writes the 500 response.
func (p *Server) respond(c *gin.Context, status int, v easyjson.Marshaler) {
	if err := libhttp.RespondSuccess(c, status, v); err != nil && !libhttp.IsClientGone(c, err) {
		p.logger.Error("write gateway response", zap.Error(err))
	}
}

// respondError maps an error from a usecase to an HTTP error response. An
// unknown error is logged and reported as a 500 without its details.
func (p *Server) respondError(c *gin.Context, err error) {
	st, _ := status.FromError(err)
	switch st.Code() {
	case codes.InvalidArgument:
		libhttp.RespondError(c, nethttp.StatusBadRequest, "invalid_request", st.Message())

	case codes.NotFound:
		libhttp.RespondError(c, nethttp.StatusNotFound, "not_found", "wallet not found")

	case codes.AlreadyExists:
		libhttp.RespondError(c, nethttp.StatusConflict, "already_exists", "wallet already exists")

	case codes.Aborted:
		libhttp.RespondError(c, nethttp.StatusConflict, "conflict", "request conflict")

	case codes.Unavailable:
		libhttp.RespondError(c, nethttp.StatusServiceUnavailable, "unavailable", "wallet service unavailable")

	case codes.DeadlineExceeded:
		libhttp.RespondError(c, nethttp.StatusGatewayTimeout, "timeout", "wallet service timeout")

	default:
		p.logger.Error("gateway request failed", zap.Error(err))
		libhttp.RespondError(c, nethttp.StatusInternalServerError, "internal_error", liberr.ErrInternal.Error())
	}
}
