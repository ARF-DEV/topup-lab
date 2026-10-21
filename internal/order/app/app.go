package app

import (
	"context"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/order/store"
)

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

func (svc *service) OrderList(ctx context.Context, cmd order.OrderListCommand) error {
	return nil
}
