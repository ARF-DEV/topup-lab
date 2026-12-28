// Package logging provides the process-wide structured logger (zerolog).
//
// Records are JSON lines on stdout. HTTP handlers should log through
// FromContext so every line carries the request_id set by the request logger
// middleware.
package logging

import (
	"context"
	"os"

	"github.com/rs/zerolog"
)

// Logger is the process-wide logger. Call SetLevel once at startup.
var Logger = zerolog.New(os.Stdout).With().Timestamp().Logger()

// SetLevel sets the global level: "debug", "info", "warn" or "error".
func SetLevel(level string) error {
	lvl, err := zerolog.ParseLevel(level)
	if err != nil {
		return err
	}
	zerolog.SetGlobalLevel(lvl)
	return nil
}

type ctxKey struct{}

// IntoContext returns a copy of ctx carrying l.
func IntoContext(ctx context.Context, l *zerolog.Logger) context.Context {
	return context.WithValue(ctx, ctxKey{}, l)
}

// FromContext returns the request-scoped logger when one is attached,
// otherwise the process-wide Logger.
func FromContext(ctx context.Context) *zerolog.Logger {
	if l, ok := ctx.Value(ctxKey{}).(*zerolog.Logger); ok && l != nil {
		return l
	}
	return &Logger
}
