package app

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/platform/http/response"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type fakeOrderStore struct {
	genID     int
	orderList []order.Order

	errorOnInsertOrder                bool
	errorOnGetOrderWithIdempotencyKey bool
	errorOnFindOrders                 bool
	errorOnCountOrders                bool
}

func (o *fakeOrderStore) recordOrderCreate(userID int64, gameID int64, idempotencyKey string, status order.OrderStatus, amount decimal.Decimal) {
	o.genID++
	if o.orderList == nil {
		o.orderList = []order.Order{}
	}
	o.orderList = append(o.orderList, order.Order{ID: int64(o.genID), UserID: userID, IdempotencyKey: idempotencyKey, Status: status, GameID: gameID, Amount: amount})
}

func (o *fakeOrderStore) FindOrders(ctx context.Context, page int, size int) ([]order.Order, error) {
	if o.errorOnFindOrders {
		return nil, fmt.Errorf("generic")
	}
	l := o.orderList
	offset := (page - 1) * size

	return l[offset:min(len(l), offset+size)], nil
}

func (o *fakeOrderStore) CountOrders(ctx context.Context) (int, error) {
	if o.errorOnCountOrders {
		return 0, fmt.Errorf("generic")
	}
	return len(o.orderList), nil
}

func (o *fakeOrderStore) GetOrderWithIdempotencyKey(ctx context.Context, userID int64, idempotencyKey string) (order.Order, error) {
	if o.errorOnGetOrderWithIdempotencyKey {
		return order.Order{}, fmt.Errorf("generic")
	}
	for _, v := range o.orderList {
		if v.UserID == userID && v.IdempotencyKey == idempotencyKey {
			return v, nil
		}
	}
	return order.Order{}, sql.ErrNoRows
}

func (o *fakeOrderStore) InsertOrder(ctx context.Context, userID int64, gameID int64, status order.OrderStatus, idempotencyKey string, amount decimal.Decimal) (bool, error) {
	if o.errorOnInsertOrder {
		return false, fmt.Errorf("generic")
	}
	for _, v := range o.orderList {
		if v.UserID == userID && v.IdempotencyKey == idempotencyKey {
			return false, nil
		}
	}
	o.recordOrderCreate(userID, gameID, idempotencyKey, status, amount)
	return true, nil
}

type createPaymentCall struct {
	userID, orderID int64
	idempotencyKey  string
	amount          decimal.Decimal
}
type fakePaymentService struct {
	createPaymentCalls   []createPaymentCall
	errorOnCreatePayment bool
}

func (p *fakePaymentService) CreatePayment(ctx context.Context, userID, orderID int64, idempotencyKey string, amount decimal.Decimal) (int, error) {
	p.createPaymentCalls = append(p.createPaymentCalls, createPaymentCall{
		userID:         userID,
		orderID:        orderID,
		idempotencyKey: idempotencyKey,
		amount:         amount,
	})
	if p.errorOnCreatePayment {
		return 0, fmt.Errorf("generic")
	}
	return 0, nil
}

func TestCreateOrder(t *testing.T) {
	t.Run("success creating an order", func(t *testing.T) {
		ctx := t.Context()
		o := fakeOrderStore{}
		p := fakePaymentService{}
		svc := New(&o, &p)

		id, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})

		assert.Nil(t, err)
		require.Len(t, o.orderList, 1)
		or := o.orderList[0]
		assert.Equal(t, int64(1), or.GameID)
		assert.Equal(t, 1, id)
		assert.Equal(t, order.Pending, or.Status)
		assert.Equal(t, decimal.RequireFromString("1000"), or.Amount)

		require.Len(t, p.createPaymentCalls, 1)
		assert.Equal(t, createPaymentCall{
			userID:         int64(singleUserID),
			orderID:        or.ID,
			idempotencyKey: "1",
			amount:         decimal.RequireFromString("1000"),
		}, p.createPaymentCalls[0])
	})

	t.Run("return error on failed create query", func(t *testing.T) {
		ctx := t.Context()
		o := fakeOrderStore{errorOnInsertOrder: true}
		p := fakePaymentService{}
		svc := New(&o, &p)
		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Error(t, err)
		assert.Len(t, o.orderList, 0)
		assert.Len(t, p.createPaymentCalls, 0)
	})
	t.Run("conflict error on create order with the same idewmpotencyKey but different body", func(t *testing.T) {
		ctx := t.Context()
		o := fakeOrderStore{}
		p := fakePaymentService{}
		svc := New(&o, &p)

		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Nil(t, err)
		_, err = svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         2,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.NotNil(t, err)
		assert.ErrorIs(t, err, response.NewError(response.Conflict, "conflict on the same idempotency key"))

		// assert that the only order created is the first one
		require.Len(t, o.orderList, 1)
		or := o.orderList[0]
		assert.Equal(t, int64(1), or.GameID)
		assert.Equal(t, decimal.RequireFromString("1000"), or.Amount)
		assert.Equal(t, order.Pending, or.Status)

		// assert that create paykment only called once
		require.Len(t, p.createPaymentCalls, 1)
		assert.Equal(t, createPaymentCall{
			userID:         int64(singleUserID),
			orderID:        or.ID,
			idempotencyKey: "1",
			amount:         decimal.RequireFromString("1000"),
		}, p.createPaymentCalls[0])
	})
	t.Run("error on get order", func(t *testing.T) {
		ctx := t.Context()
		o := fakeOrderStore{errorOnGetOrderWithIdempotencyKey: true}
		p := fakePaymentService{}
		svc := New(&o, &p)

		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Error(t, err)
		assert.Len(t, o.orderList, 1)
		assert.Len(t, p.createPaymentCalls, 0)
	})
	t.Run("error on create payment", func(t *testing.T) {
		ctx := t.Context()
		o := fakeOrderStore{}
		p := fakePaymentService{errorOnCreatePayment: true}

		svc := New(&o, &p)
		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Error(t, err)
		assert.Len(t, o.orderList, 1)
		assert.Len(t, p.createPaymentCalls, 1)
	})
}

func TestListOrder(t *testing.T) {
	t.Run("get order list", func(t *testing.T) {
		ctx := t.Context()
		o := fakeOrderStore{}
		svc := New(&o, &fakePaymentService{})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "1"})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "3"})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "2"})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "2"})

		r, err := svc.ListOrder(ctx, order.OrderListCommand{
			Page: 1,
			Size: 2,
		})

		assert.Nil(t, err)
		assert.Len(t, r.Items, 2)
		assert.Equal(t, r.Meta, order.MetaData{Page: 1, Size: 2, TotalPage: 2, TotalSize: 3})
	})
	t.Run("return error on get list", func(t *testing.T) {
		ctx := t.Context()
		o := fakeOrderStore{errorOnFindOrders: true}
		svc := New(&o, &fakePaymentService{})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "1"})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "3"})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "2"})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "2"})

		_, err := svc.ListOrder(ctx, order.OrderListCommand{
			Page: 1,
			Size: 2,
		})

		assert.Error(t, err)
	})
	t.Run("return error on count list", func(t *testing.T) {
		ctx := t.Context()
		o := fakeOrderStore{errorOnCountOrders: true}
		svc := New(&o, &fakePaymentService{})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "1"})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "3"})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "2"})
		_, _ = svc.CreateOrder(ctx, order.CreateOrderCommand{Amount: decimal.RequireFromString("1000"), GameID: 1, IdempotencyKey: "2"})

		_, err := svc.ListOrder(ctx, order.OrderListCommand{
			Page: 1,
			Size: 2,
		})

		assert.Error(t, err)
	})
}
