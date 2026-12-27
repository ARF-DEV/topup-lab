// Package health exposes the liveness and readiness endpoints.
package health

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/arf-dev/topup-lab/internal/platform/logging"
)

// Register mounts GET /healthz (process is up) and GET /readyz (dependencies
// answer). The readiness probe gives ping two seconds.
func Register(r chi.Router, ping func(context.Context) error) {
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		write(w, http.StatusOK, "ok")
	})
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()
		if err := ping(ctx); err != nil {
			logging.FromContext(req.Context()).Error().Err(err).Msg("readiness probe failed")
			write(w, http.StatusServiceUnavailable, "unavailable")
			return
		}
		write(w, http.StatusOK, "ready")
	})
}

func write(w http.ResponseWriter, code int, status string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}
