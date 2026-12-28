package app

import (
	"context"
	"fmt"
	"math"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/order/rest"
	"github.com/arf-dev/topup-lab/internal/platform/http/response"
	"github.com/arf-dev/topup-lab/internal/platform/logging"
	"github.com/shopspring/decimal"
)

var (
	singleUserID int               = 12 // TODO: for now, assume only user id 12
	_            rest.OrderService = &service{}

	ErrUnauthorizedWrite error = fmt.Errorf("unauthorized write")
)

type OrderStorage interface {
	FindOrders(ctx context.Context, page int, size int) ([]order.Order, error)
	CountOrders(ctx context.Context) (int, error)
	// TODO: once we have authentication we can do away with userID as an argument and use context instead
	InsertOrder(ctx context.Context, userID int64, gameID int64, status order.OrderStatus, idempotencyKey string, amount decimal.Decimal) (bool, error)
	GetOrderWithIdempotencyKey(ctx context.Context, userID int64, idempotencyKey string) (order.Order, error)
}

type PaymentService interface {
	CreatePayment(ctx context.Context, userID int64, orderID int64, idempotencyKey string, amount decimal.Decimal) (int, error)
}

type service struct {
	store          OrderStorage
	paymentService PaymentService
}

func New(store OrderStorage, paymentService PaymentService) service {
	return service{
		store:          store,
		paymentService: paymentService,
	}
}

func (svc *service) CreateOrder(ctx context.Context, cmd order.CreateOrderCommand) (int, error) {
	// TODO: expand once this project have multi-user
	isAffected, err := svc.store.InsertOrder(
		ctx,
		int64(singleUserID),
		cmd.GameID,
		order.Pending,
		cmd.IdempotencyKey,
		cmd.Amount)
	if err != nil {
		logging.FromContext(ctx).Error().Err(err).Msg("order: insert order")
		return 0, response.NewError(response.InternalError, "Internal Server Error")
	}
	if !isAffected {
		logging.FromContext(ctx).Info().Str("idempotency_key", cmd.IdempotencyKey).Msg("order: already exists, returning existing order")
	}

	o, err := svc.store.GetOrderWithIdempotencyKey(ctx, int64(singleUserID), cmd.IdempotencyKey)
	if err != nil {
		logging.FromContext(ctx).Error().Err(err).Msg("order: get order by idempotency key")
		return 0, response.NewError(response.InternalError, "Internal Server Error")
	}

	if !isAffected && !cmd.IsEqual(o) {
		logging.FromContext(ctx).Warn().Str("idempotency_key", cmd.IdempotencyKey).Msg("order: idempotency conflict")
		return 0, response.NewError(response.Conflict, "conflict on the same idempotency key")
	}

	if _, err := svc.paymentService.CreatePayment(
		ctx,
		int64(singleUserID),
		o.ID,
		cmd.IdempotencyKey,
		cmd.Amount); err != nil {
		logging.FromContext(ctx).Error().Err(err).Msg("order: create payment")
		return 0, response.NewError(response.InternalError, "Internal Server Error")
	}

	return int(o.ID), nil
}

func (svc *service) ListOrder(ctx context.Context, cmd order.OrderListCommand) (order.OrderListResult, error) {
	cmd.Normalized()
	orders, err := svc.store.FindOrders(ctx, int(cmd.Page), int(cmd.Size))
	if err != nil {
		logging.FromContext(ctx).Error().Err(err).Msg("order: find orders")
		return order.OrderListResult{}, response.NewError(response.InternalError, "internal server error")
	}
	count, err := svc.store.CountOrders(ctx)
	if err != nil {
		logging.FromContext(ctx).Error().Err(err).Msg("order: count orders")
		return order.OrderListResult{}, response.NewError(response.InternalError, "internal server error")
	}

	result := order.OrderListResult{
		Items: []order.OrderResult{},
		Meta:  order.MetaData{},
	}
	for _, o := range orders {
		result.Items = append(result.Items, order.OrderResult{
			ID: o.ID, Status: o.Status, CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt,
		})
	}

	result.Meta.Page = cmd.Page
	result.Meta.Size = cmd.Size
	result.Meta.TotalPage = int64(math.Ceil(float64(count) / float64(cmd.Size)))
	result.Meta.TotalSize = int64(count)

	return result, nil
}
