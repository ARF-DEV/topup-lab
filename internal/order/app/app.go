package app

import (
	"context"
	"log"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/order/rest"
	"github.com/arf-dev/topup-lab/internal/platform/http/response"
)

var _ rest.OrderService = &service{}

type OrderStorage interface {
	FindOrders(ctx context.Context, page int, size int) ([]order.Order, error)
	CountOrders(ctx context.Context, page int, size int) (int, error)
}

type service struct {
	store OrderStorage
}

func New(store OrderStorage) service {
	return service{
		store: store,
	}
}

func (svc *service) CreateOrder(ctx context.Context, cmd order.CreateOrderCommand) error {
	return nil
}

func (svc *service) ListOrder(ctx context.Context, cmd order.OrderListCommand) (order.OrderListResult, error) {
	orders, err := svc.store.FindOrders(ctx, int(cmd.Page), int(cmd.Size))
	if err != nil {
		log.Printf("[order][ListOrders] FindOrders: %v", err)
		return order.OrderListResult{}, response.NewError(response.InternalError, "internal server error")
	}
	count, err := svc.store.CountOrders(ctx, int(cmd.Page), int(cmd.Size))
	if err != nil {
		log.Printf("[order][CountOrders] FindOrders: %v", err)
		return order.OrderListResult{}, response.NewError(response.InternalError, "internal server error")
	}

	result := order.OrderListResult{
		Items: []order.OrderResult{},
		Meta:  order.MetaData{},
	}
	for _, o := range orders {
		result.Items = append(result.Items, order.OrderResult{
			o.ID, o.Status, o.CreatedAt, o.UpdatedAt,
		})
	}

	result.Meta.Page = cmd.Page
	result.Meta.Size = cmd.Size
	result.Meta.TotalPage = (int64(count) / int64(cmd.Size)) + 1
	result.Meta.TotalSize = int64(count)

	return result, nil
}
