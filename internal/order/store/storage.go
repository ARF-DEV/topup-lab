package store

import "github.com/arf-dev/topup-lab/internal/platform/postgres"

type Storage struct {
	pgPlatform *postgres.PostgresPlatform
}

func New(pgPlatform *postgres.PostgresPlatform) Storage {
	return Storage{
		pgPlatform: pgPlatform,
	}
}
