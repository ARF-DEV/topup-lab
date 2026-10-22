package store

import (
	"context"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/order/app"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
)

type Storage struct {
	pgPlatform *postgres.PostgresPlatform
}

var _ app.OrderStorage = &Storage{}

func New(pgPlatform *postgres.PostgresPlatform) Storage {
	return Storage{
		pgPlatform: pgPlatform,
	}
}

// TODO: implement queries
func (st *Storage) FindOrders(ctx context.Context, page, size int) ([]order.Order, error) {
	return nil, nil
}

func (st *Storage) CountOrders(ctx context.Context, page, size int) (int, error) {
	return 0, nil
}
