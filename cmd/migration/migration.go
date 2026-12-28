package main

import (
	"context"
	"os"

	orderstore "github.com/arf-dev/topup-lab/internal/order/store"
	paymentstore "github.com/arf-dev/topup-lab/internal/payment/store"
	"github.com/arf-dev/topup-lab/internal/platform/config"
	"github.com/arf-dev/topup-lab/internal/platform/logging"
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
	log := logging.Logger
	if len(os.Args) < 2 {
		log.Fatal().Msg("command should be [command] [init / drop]")
	}
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("load config")
	}
	ctx := context.Background()
	pgPlatform, err := postgres.Open(ctx, cfg.DBHost)
	if err != nil {
		log.Fatal().Err(err).Msg("open postgres")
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
				log.Fatal().Err(err).Str("operation", operation).Msg("storage init failed")
			}
		}
	case dropOp:
		for _, initiator := range []StorageDropHandler{
			&orderStore,
			&paymentStore,
		} {
			if err := initiator.Drop(ctx); err != nil {
				log.Fatal().Err(err).Str("operation", operation).Msg("storage drop failed")
			}
		}
	default:
		log.Fatal().Str("operation", operation).Msg("operation should be init or drop")
	}

	log.Info().Str("operation", operation).Msg("migration done")
}
