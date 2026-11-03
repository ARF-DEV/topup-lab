package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	orderadapter "github.com/arf-dev/topup-lab/internal/order/adapter"
	orderapp "github.com/arf-dev/topup-lab/internal/order/app"
	orderrest "github.com/arf-dev/topup-lab/internal/order/rest"
	orderstore "github.com/arf-dev/topup-lab/internal/order/store"
	paymentadapter "github.com/arf-dev/topup-lab/internal/payment/adapter"
	paymentapp "github.com/arf-dev/topup-lab/internal/payment/app"
	paymentstore "github.com/arf-dev/topup-lab/internal/payment/store"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
	"github.com/go-chi/chi/v5"
)

func main() {
	ctx := context.Background()
	r := chi.NewRouter()

	// TODO: refactor configs
	dbHost := os.Getenv("DB_HOST")
	pgPlatform, err := postgres.Open(ctx, dbHost)
	if err != nil {
		log.Fatalln(err)
	}
	paymentProviderNoOp := paymentadapter.New()
	paymentStore := paymentstore.New(&pgPlatform)
	paymentService := paymentapp.New(&paymentProviderNoOp, &paymentStore)

	orderAdapter := orderadapter.New(&paymentService)
	orderStore := orderstore.New(&pgPlatform)
	orderSvc := orderapp.New(&orderStore, &orderAdapter)
	orderRest := orderrest.New(&orderSvc)
	if err := orderRest.Register(r); err != nil {
		log.Fatalln(err)
	}

	server := http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	sCtx, stop := signal.NotifyContext(ctx, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		if err := server.ListenAndServe(); err != nil {
			log.Fatalln(err)
		}
	}()

	log.Println("api is running at port :8080")
	<-sCtx.Done()
	stop()

	shutDownCtx, cancel := context.WithTimeout(ctx, time.Second*10)
	defer cancel()
	if err := server.Shutdown(shutDownCtx); err != nil {
		log.Fatalf("failed to shutdown: %v\n", err)
	}

	log.Printf("server quit\n")
}
