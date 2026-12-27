package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"syscall"

	orderapp "github.com/arf-dev/topup-lab/internal/order/app"
	orderport "github.com/arf-dev/topup-lab/internal/order/port"
	orderrest "github.com/arf-dev/topup-lab/internal/order/rest"
	orderstore "github.com/arf-dev/topup-lab/internal/order/store"
	paymentadapter "github.com/arf-dev/topup-lab/internal/payment/adapter"
	paymentapp "github.com/arf-dev/topup-lab/internal/payment/app"
	paymentstore "github.com/arf-dev/topup-lab/internal/payment/store"
	"github.com/arf-dev/topup-lab/internal/platform/config"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
	"github.com/go-chi/chi/v5"
)

func main() {
	if err := run(); err != nil {
		log.Fatalln(err)
	}
}

func run() error {
	ctx := context.Background()
	cfg, err := config.Load()
	if err != nil {
		return err
	}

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

	r := chi.NewRouter()
	if err := orderRest.Register(r); err != nil {
		return err
	}

	server := http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: r,
	}

	sCtx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		log.Printf("api is running at %s", cfg.HTTPAddr)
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

	log.Printf("server quit")
	return nil
}
