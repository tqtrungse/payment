package http

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"syscall"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/mailru/easyjson/jwriter"
	"github.com/stretchr/testify/require"

	liberr "github.com/tqtrungse/payment/internal/platform/error"
)

type easyJSONBody struct {
	text string
}

func (b easyJSONBody) MarshalEasyJSON(w *jwriter.Writer) {
	w.RawString(b.text)
}

type failingMarshaler struct {
	err error
}

func (m failingMarshaler) MarshalEasyJSON(w *jwriter.Writer) {
	w.Error = m.err
}

type failingWriter struct {
	header http.Header
	status int
	err    error
}

func newFailingWriter(err error) *failingWriter {
	return &failingWriter{header: http.Header{}, err: err}
}

func (w *failingWriter) Header() http.Header { return w.header }

func (w *failingWriter) WriteHeader(status int) { w.status = status }

func (w *failingWriter) Write([]byte) (int, error) { return 0, w.err }

func newTestContext(w http.ResponseWriter) *gin.Context {
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodPost, "/", nil)
	return c
}

func TestRespondError(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	c := newTestContext(recorder)

	RespondError(c, http.StatusUnauthorized, "invalid_token", "failed to verify token")

	require.Equal(t, http.StatusUnauthorized, recorder.Code)
	require.Equal(t, ContentTypeJSON, recorder.Header().Get("Content-Type"))
	require.JSONEq(t, `{"error":"invalid_token","error_description":"failed to verify token"}`, recorder.Body.String())
	require.True(t, c.IsAborted())
}

func TestRespondSuccess(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	c := newTestContext(recorder)

	const body = `{"id":"42"}`
	err := RespondSuccess(c, http.StatusCreated, easyJSONBody{text: body})
	require.NoError(t, err)

	require.Equal(t, http.StatusCreated, recorder.Code)
	require.Equal(t, ContentTypeJSON, recorder.Header().Get("Content-Type"))
	require.Equal(t, strconv.Itoa(len(body)), recorder.Header().Get("Content-Length"))
	require.Equal(t, body, recorder.Body.String())
	require.Empty(t, c.Errors)
}

func TestRespondSuccessEncodeFailure(t *testing.T) {
	t.Parallel()

	recorder := httptest.NewRecorder()
	c := newTestContext(recorder)

	err := RespondSuccess(c, http.StatusOK, failingMarshaler{err: errors.New("boom")})
	require.ErrorIs(t, err, liberr.ErrHttpEncode)
	require.ErrorContains(t, err, "boom")

	// The response must not contain the encode error.
	require.Equal(t, http.StatusInternalServerError, recorder.Code)
	require.JSONEq(t, `{"error":"internal_error","error_description":"internal error"}`, recorder.Body.String())
	require.NotContains(t, recorder.Body.String(), "boom")
	require.True(t, c.IsAborted())
}

func TestRespondSuccessWriteFailure(t *testing.T) {
	t.Parallel()

	writer := newFailingWriter(syscall.EPIPE)
	c := newTestContext(writer)

	err := RespondSuccess(c, http.StatusOK, easyJSONBody{text: `{"ok":true}`})
	require.ErrorIs(t, err, syscall.EPIPE)

	// The status line went out before the write failed, so the response cannot
	// change to a 500.
	require.Equal(t, http.StatusOK, writer.status)
	require.Equal(t, ContentTypeJSON, writer.Header().Get("Content-Type"))
	require.Len(t, c.Errors, 1)
	require.ErrorIs(t, c.Errors[0].Err, syscall.EPIPE)
}
