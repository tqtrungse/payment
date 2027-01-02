package v1_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"go.uber.org/zap"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	domainwallet "github.com/tqtrungse/payment/internal/gateway/domain/wallet"
	httpv1 "github.com/tqtrungse/payment/internal/gateway/endpoint/http/v1"
	"github.com/tqtrungse/payment/internal/gateway/usecase/port"
	"github.com/tqtrungse/payment/internal/gateway/usecase/port/mocks"
)

const testWalletID = "0190a5a0-0000-7000-8000-000000000001"

type testMocks struct {
	creator *mocks.MockWalletCreator
	getter  *mocks.MockWalletGetter
	balance *mocks.MockWalletBalanceGetter
}

func newTestEngine(t *testing.T) (*gin.Engine, testMocks) {
	t.Helper()

	controller := gomock.NewController(t)
	m := testMocks{
		creator: mocks.NewMockWalletCreator(controller),
		getter:  mocks.NewMockWalletGetter(controller),
		balance: mocks.NewMockWalletBalanceGetter(controller),
	}

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	server := httpv1.NewServer(zap.NewNop(), m.creator, m.getter, m.balance)
	server.Mount(engine.Group("/api"))
	return engine, m
}

func TestCreateWallet(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse(testWalletID)

	for _, test := range []struct {
		name       string
		body       string
		creatorID  uuid.UUID
		creatorErr error
		wantStatus int
		wantBody   string
		wantCalled bool
	}{
		{
			name:       "creates a wallet",
			body:       `{"currency":"USD"}`,
			creatorID:  walletID,
			wantStatus: http.StatusCreated,
			wantBody:   `{"id":"` + testWalletID + `"}`,
			wantCalled: true,
		},
		{
			name:       "rejects invalid JSON",
			body:       `{"currency":`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid_request","error_description":"request body must be a JSON object with a currency field"}`,
		},
		{
			name:       "rejects lowercase currency",
			body:       `{"currency":"usd"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid_request","error_description":"currency must be a 3-letter uppercase ISO 4217 code"}`,
		},
		{
			name:       "rejects short currency",
			body:       `{"currency":"US"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid_request","error_description":"currency must be a 3-letter uppercase ISO 4217 code"}`,
		},
		{
			name:       "maps already exists",
			body:       `{"currency":"USD"}`,
			creatorErr: status.Error(codes.AlreadyExists, "duplicate key error"),
			wantStatus: http.StatusConflict,
			wantBody:   `{"error":"already_exists","error_description":"wallet already exists"}`,
			wantCalled: true,
		},
		{
			name:       "maps invalid argument",
			body:       `{"currency":"USD"}`,
			creatorErr: status.Error(codes.InvalidArgument, "invalid account normal balance"),
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid_request","error_description":"invalid account normal balance"}`,
			wantCalled: true,
		},
		{
			name:       "hides unknown error",
			body:       `{"currency":"USD"}`,
			creatorErr: errors.New("connection refused"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"error":"internal_error","error_description":"internal error"}`,
			wantCalled: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			engine, m := newTestEngine(t)
			if test.wantCalled {
				m.creator.
					EXPECT().
					Create(gomock.Any(), port.CreateWalletRequest{Currency: "USD"}).
					Return(test.creatorID, test.creatorErr)
			}

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodPost, "/api/v1/wallets", strings.NewReader(test.body))
			request.Header.Set("Content-Type", "application/json")
			engine.ServeHTTP(recorder, request)

			require.Equal(t, test.wantStatus, recorder.Code)
			require.JSONEq(t, test.wantBody, recorder.Body.String())
		})
	}
}

func TestGetWallet(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse(testWalletID)
	wallet := domainwallet.Info{
		ID:        walletID,
		OwnerID:   "owner-1",
		Currency:  "USD",
		CreatedAt: time.Date(2026, time.December, 26, 10, 0, 0, 0, time.UTC),
	}

	for _, test := range []struct {
		name       string
		path       string
		getterResp domainwallet.Info
		getterErr  error
		wantStatus int
		wantBody   string
		wantCalled bool
	}{
		{
			name:       "returns the wallet",
			path:       "/api/v1/wallets/" + testWalletID,
			getterResp: wallet,
			wantStatus: http.StatusOK,
			wantBody:   `{"id":"` + testWalletID + `","owner_id":"owner-1","currency":"USD","created_at":"2026-12-26T10:00:00Z"}`,
			wantCalled: true,
		},
		{
			name:       "rejects a non-v7 wallet ID",
			path:       "/api/v1/wallets/11111111-1111-4111-8111-111111111111",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid_request","error_description":"UUID must be a canonical UUIDv7"}`,
		},
		{
			name:       "rejects a malformed wallet ID",
			path:       "/api/v1/wallets/not-a-uuid",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid_request","error_description":"UUID must be a canonical UUIDv7"}`,
		},
		{
			name:       "maps not found",
			path:       "/api/v1/wallets/" + testWalletID,
			getterErr:  status.Error(codes.NotFound, "not found error"),
			wantStatus: http.StatusNotFound,
			wantBody:   `{"error":"not_found","error_description":"wallet not found"}`,
			wantCalled: true,
		},
		{
			name:       "maps unavailable",
			path:       "/api/v1/wallets/" + testWalletID,
			getterErr:  status.Error(codes.Unavailable, "connection refused"),
			wantStatus: http.StatusServiceUnavailable,
			wantBody:   `{"error":"unavailable","error_description":"wallet service unavailable"}`,
			wantCalled: true,
		},
		{
			name:       "maps deadline exceeded",
			path:       "/api/v1/wallets/" + testWalletID,
			getterErr:  status.Error(codes.DeadlineExceeded, "timeout"),
			wantStatus: http.StatusGatewayTimeout,
			wantBody:   `{"error":"timeout","error_description":"wallet service timeout"}`,
			wantCalled: true,
		},
		{
			name:       "maps aborted",
			path:       "/api/v1/wallets/" + testWalletID,
			getterErr:  status.Error(codes.Aborted, "aborted"),
			wantStatus: http.StatusConflict,
			wantBody:   `{"error":"conflict","error_description":"request conflict"}`,
			wantCalled: true,
		},
		{
			name:       "hides unknown error",
			path:       "/api/v1/wallets/" + testWalletID,
			getterErr:  errors.New("secret detail"),
			wantStatus: http.StatusInternalServerError,
			wantBody:   `{"error":"internal_error","error_description":"internal error"}`,
			wantCalled: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			engine, m := newTestEngine(t)
			if test.wantCalled {
				m.getter.
					EXPECT().
					Get(gomock.Any(), walletID).
					Return(test.getterResp, test.getterErr)
			}

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			engine.ServeHTTP(recorder, request)

			require.Equal(t, test.wantStatus, recorder.Code)
			require.JSONEq(t, test.wantBody, recorder.Body.String())
			require.NotContains(t, recorder.Body.String(), "secret detail")
		})
	}
}

func TestGetBalance(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse(testWalletID)

	for _, test := range []struct {
		name        string
		path        string
		balanceResp domainwallet.Balance
		balanceErr  error
		wantStatus  int
		wantBody    string
		wantCalled  bool
	}{
		{
			name: "returns the balance",
			path: "/api/v1/wallets/" + testWalletID + "/balance",
			balanceResp: domainwallet.Balance{
				WalletID:    walletID,
				AmountMinor: 1050,
				Currency:    "USD",
			},
			wantStatus: http.StatusOK,
			wantBody:   `{"wallet_id":"` + testWalletID + `","balance":{"amount_minor":1050,"currency":"USD"}}`,
			wantCalled: true,
		},
		{
			name:       "rejects a malformed wallet ID",
			path:       "/api/v1/wallets/not-a-uuid/balance",
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid_request","error_description":"UUID must be a canonical UUIDv7"}`,
		},
		{
			name:       "maps not found",
			path:       "/api/v1/wallets/" + testWalletID + "/balance",
			balanceErr: status.Error(codes.NotFound, "not found error"),
			wantStatus: http.StatusNotFound,
			wantBody:   `{"error":"not_found","error_description":"wallet not found"}`,
			wantCalled: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			engine, m := newTestEngine(t)
			if test.wantCalled {
				m.balance.
					EXPECT().
					Get(gomock.Any(), walletID).
					Return(test.balanceResp, test.balanceErr)
			}

			recorder := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			engine.ServeHTTP(recorder, request)

			require.Equal(t, test.wantStatus, recorder.Code)
			require.JSONEq(t, test.wantBody, recorder.Body.String())
		})
	}
}

func TestCreateWalletContentType(t *testing.T) {
	t.Parallel()

	walletID := uuid.MustParse(testWalletID)
	engine, m := newTestEngine(t)
	m.creator.
		EXPECT().
		Create(gomock.Any(), port.CreateWalletRequest{Currency: "USD"}).
		Return(walletID, nil)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodPost, "/api/v1/wallets", strings.NewReader(`{"currency":"USD"}`))
	engine.ServeHTTP(recorder, request)

	require.Equal(t, http.StatusCreated, recorder.Code)
	require.Equal(t, "application/json; charset=utf-8", recorder.Header().Get("Content-Type"))

	var body map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	require.Equal(t, map[string]any{"id": testWalletID}, body)
}
