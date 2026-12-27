package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/arf-dev/topup-lab/internal/platform/logging"
)

func TestRequestLoggerAttachesRequestIDAndLogs(t *testing.T) {
	prev := logging.Logger
	t.Cleanup(func() { logging.Logger = prev })

	var buf bytes.Buffer
	logging.Logger = zerolog.New(&buf)

	var seenRequestID string
	h := chimw.RequestID(RequestLogger(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l := logging.FromContext(r.Context())
		l.Info().Msg("inside handler")
		seenRequestID = l.GetLevel().String() // just to prove logger is usable
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("abcd"))
	})))

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/orders", nil)
	req.Header.Set("X-Request-Id", "req-123")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	require.Len(t, lines, 2, "one line from the handler, one from the middleware")

	var inner, outer map[string]any
	require.NoError(t, json.Unmarshal([]byte(lines[0]), &inner))
	require.NoError(t, json.Unmarshal([]byte(lines[1]), &outer))

	assert.Equal(t, "inside handler", inner["message"])
	assert.Equal(t, "req-123", inner["request_id"])

	assert.Equal(t, "http request", outer["message"])
	assert.Equal(t, "req-123", outer["request_id"])
	assert.Equal(t, "POST", outer["method"])
	assert.Equal(t, "/orders", outer["path"])
	assert.Equal(t, float64(201), outer["status"])
	assert.Equal(t, float64(4), outer["bytes"])
	_, hasDur := outer["duration_ms"]
	assert.True(t, hasDur)
	_ = seenRequestID
}
