package middleware

import (
	"errors"
	"net/http"
	"runtime/debug"

	"github.com/arf-dev/topup-lab/internal/platform/logging"
)

// Recoverer turns a panic in a handler into a logged 500 JSON response.
func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}
			if err, ok := rec.(error); ok && errors.Is(err, http.ErrAbortHandler) {
				panic(rec) // net/http uses this to abort a response; let it through
			}
			logging.FromContext(r.Context()).Error().
				Interface("panic", rec).
				Str("stack", string(debug.Stack())).
				Msg("http: panic recovered")
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"code":"Internal Error","message":"Internal Server Error","data":null}`))
		}()
		next.ServeHTTP(w, r)
	})
}
