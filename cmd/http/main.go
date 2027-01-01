package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"

	orderapp "github.com/arf-dev/topup-lab/internal/order/app"
	orderport "github.com/arf-dev/topup-lab/internal/order/port"
	orderrest "github.com/arf-dev/topup-lab/internal/order/rest"
	orderstore "github.com/arf-dev/topup-lab/internal/order/store"
	paymentadapter "github.com/arf-dev/topup-lab/internal/payment/adapter"
	paymentapp "github.com/arf-dev/topup-lab/internal/payment/app"
	"github.com/arf-dev/topup-lab/internal/payment/cron"
	paymentstore "github.com/arf-dev/topup-lab/internal/payment/store"
	"github.com/arf-dev/topup-lab/internal/platform/config"
	"github.com/arf-dev/topup-lab/internal/platform/http/health"
	"github.com/arf-dev/topup-lab/internal/platform/http/metrics"
	"github.com/arf-dev/topup-lab/internal/platform/http/middleware"
	"github.com/arf-dev/topup-lab/internal/platform/logging"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
)

func main() {
	if err := run(); err != nil {
		logging.Logger.Fatal().Err(err).Msg("server failed")
	}
}

func run() error {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if err := logging.SetLevel(cfg.LogLevel); err != nil {
		return err
	}
	log := logging.Logger

	pgPlatform, err := postgres.Open(ctx, cfg.DBHost)
	if err != nil {
		return err
	}
	defer func() { _ = pgPlatform.Close(ctx) }()

	paymentProviderNoOp := paymentadapter.New()
	paymentStore := paymentstore.New(&pgPlatform)
	paymentService := paymentapp.New(&paymentProviderNoOp, &paymentStore)

	orderAdapter := orderport.New(&paymentService)
	orderStore := orderstore.New(&pgPlatform)
	orderSvc := orderapp.New(&orderStore, &orderAdapter)
	orderRest := orderrest.New(&orderSvc)

	cronHandler := cron.NewCronHandler(&paymentService, 30*time.Second)

	m := metrics.New()

	r := chi.NewRouter()
	r.Use(chimw.RequestID, middleware.RequestLogger, m.Middleware, middleware.Recoverer)

	if err := orderRest.Register(r); err != nil {
		return err
	}
	health.Register(r, pgPlatform.Ping)
	r.Get("/metrics", m.Handler())

	server := http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,  // slowloris guard
		ReadTimeout:       10 * time.Second, // whole request including body
		WriteTimeout:      15 * time.Second, // response write deadline
		IdleTimeout:       60 * time.Second, // keep-alive idle
	}

	sCtx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	go cronHandler.Run(ctx)
	errCh := make(chan error, 1)
	go func() {
		log.Info().Str("addr", cfg.HTTPAddr).Msg("api server listening")
		errCh <- server.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		// http.ErrServerClosed is what ListenAndServe returns after Shutdown:
		// a clean stop, not a failure.
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	case <-sCtx.Done():
	}

	shutDownCtx, cancel := context.WithTimeout(ctx, cfg.ShutdownTimeout)
	defer cancel()
	if err := server.Shutdown(shutDownCtx); err != nil {
		return fmt.Errorf("shutdown: %w", err)
	}

	log.Info().Msg("server quit")
	return nil
}
