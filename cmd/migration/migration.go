package main

import (
	"context"
	"log"
	"os"

	orderstore "github.com/arf-dev/topup-lab/internal/order/store"
	paymentstore "github.com/arf-dev/topup-lab/internal/payment/store"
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
	dbHost := os.Getenv("DB_HOST")
	pgPlatform, err := postgres.Open(context.Background(), dbHost)
	if err != nil {
		log.Fatalln(err)
	}
	orderStore := orderstore.New(&pgPlatform)
	paymentStore := paymentstore.New(&pgPlatform)

	operation := os.Args[1]
	switch operation {
	case initOp:
		for _, initiator := range []StorageInitHandler{
			&orderStore,
			&paymentStore,
		} {
			err = initiator.Init(context.Background())
			if err != nil {
				log.Fatalln(err)
			}
		}
	case dropOp:
		for _, initiator := range []StorageDropHandler{
			&orderStore,
			&paymentStore,
		} {
			err = initiator.Drop(context.Background())
			if err != nil {
				log.Fatalln(err)
			}
		}
	default:
		log.Fatalln("operation should be init or drop")
	}

	log.Printf("success doing %s operation\n", operation)
}
