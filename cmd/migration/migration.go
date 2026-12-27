package main

import (
	"context"
	"log"
	"os"

	orderstore "github.com/arf-dev/topup-lab/internal/order/store"
	paymentstore "github.com/arf-dev/topup-lab/internal/payment/store"
	"github.com/arf-dev/topup-lab/internal/platform/config"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
)

const (
	initOp = "init"
	dropOp = "drop"
)

type StorageInitHandler interface {
	Init(context.Context) error
}

type StorageDropHandler interface {
	Drop(context.Context) error
}

func main() {
	if len(os.Args) < 2 {
		log.Fatalln("command should be [command] [init / drop]")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatalln(err)
	}
	ctx := context.Background()
	pgPlatform, err := postgres.Open(ctx, cfg.DBHost)
	if err != nil {
		log.Fatalln(err)
	}
	defer func() { _ = pgPlatform.Close(ctx) }()
	orderStore := orderstore.New(&pgPlatform)
	paymentStore := paymentstore.New(&pgPlatform)

	operation := os.Args[1]
	switch operation {
	case initOp:
		for _, initiator := range []StorageInitHandler{
			&orderStore,
			&paymentStore,
		} {
			if err := initiator.Init(ctx); err != nil {
				log.Fatalln(err)
			}
		}
	case dropOp:
		for _, initiator := range []StorageDropHandler{
			&orderStore,
			&paymentStore,
		} {
			if err := initiator.Drop(ctx); err != nil {
				log.Fatalln(err)
			}
		}
	default:
		log.Fatalln("operation should be init or drop")
	}

	log.Printf("success doing %s operation\n", operation)
}
