package main

import (
	"context"
	"log"
	"os"

	"github.com/arf-dev/topup-lab/internal/order/store"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
)

const (
	initOp = "init"
	dropOp = "drop"
)

type StorageInitiator interface {
	Init(context.Context) error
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
	orderStore := store.New(&pgPlatform)

	var initiator StorageInitiator = &orderStore
	operation := os.Args[1]
	switch operation {
	case initOp:
		err = initiator.Init(context.Background())
	case dropOp:
		err = initiator.Drop(context.Background())
	default:
		log.Fatalln("operation should be init or drop")
	}
	if err != nil {
		log.Fatalln(err)
	}

	log.Printf("Successfully run the %s operation\n", operation)
}
