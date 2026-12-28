package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"

	"github.com/arf-dev/topup-lab/internal/platform/logging"
)

func TestRecovererTurnsPanicIntoLogged500(t *testing.T) {
	prev := logging.Logger
	t.Cleanup(func() { logging.Logger = prev })
	var buf bytes.Buffer
	logging.Logger = zerolog.New(&buf)

	h := chimw.RequestID(RequestLogger(Recoverer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	}))))

	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/boom", nil)
	req.Header.Set("X-Request-Id", "req-panic")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusInternalServerError, rec.Code)
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))
	assert.JSONEq(t, `{"code":"Internal Error","message":"Internal Server Error","data":null}`, rec.Body.String())

	out := buf.String()
	assert.Contains(t, out, `"message":"http: panic recovered"`)
	assert.Contains(t, out, `"request_id":"req-panic"`)
	assert.Contains(t, out, `"panic":"boom"`)
	assert.Contains(t, out, `"stack"`)
}
