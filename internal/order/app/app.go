package app

import (
	"context"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/order/rest"
	"github.com/arf-dev/topup-lab/internal/order/store"
)

var _ rest.OrderService = &service{}

type service struct {
	store *store.Storage
}

func New(store *store.Storage) service {
	return service{
		store: store,
	}
}

func (svc *service) CreateOrder(ctx context.Context, cmd order.CreateOrderCommand) error {
	return nil
}

func (svc *service) ListOrder(ctx context.Context, cmd order.OrderListCommand) (order.OrderListResult, error) {
	return order.OrderListResult{}, nil
}
