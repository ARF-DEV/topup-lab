package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"github.com/arf-dev/topup-lab/internal/order/rest"
	"github.com/go-chi/chi/v5"
)

func main() {
	ctx := context.Background()
	r := chi.NewRouter()

	if err := rest.Register(r); err != nil {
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
