package app

import (
	"context"
	"database/sql"
	"fmt"
	"testing"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

type fakeOrderStore struct {
	errorOnInsertOrder   error
	createOrderCallsFreq map[string]uint64
}

func (o *fakeOrderStore) recordOrderCreate(idempotencyKey string) {
	if o.createOrderCallsFreq == nil {
		o.createOrderCallsFreq = map[string]uint64{}
	}
	o.createOrderCallsFreq[idempotencyKey]++
}

func (o *fakeOrderStore) FindOrders(ctx context.Context, page int, size int) ([]order.Order, error) {
	return nil, nil
}

func (o *fakeOrderStore) CountOrders(ctx context.Context, page int, size int) (int, error) {
	return 0, nil
}

func (o *fakeOrderStore) GetOrderWithIdempotencyKey(ctx context.Context, idempotencyKey string) (order.Order, error) {
	if _, ok := o.createOrderCallsFreq[idempotencyKey]; ok {
		return order.Order{
			IdempotencyKey: idempotencyKey,
		}, nil
	}

	return order.Order{}, sql.ErrNoRows
}

func (o *fakeOrderStore) InsertOrder(ctx context.Context, userID int64, gameID int64, idempotencyKey string) (int, error) {
	o.recordOrderCreate(idempotencyKey)
	return 0, o.errorOnInsertOrder
}

type fakePaymentService struct{}

func (p *fakePaymentService) CreatePayment(ctx context.Context, userID, orderID int64, amount decimal.Decimal) (int, error) {
	return 0, nil
}

func TestCreateOrder(t *testing.T) {
	t.Run("success creating an order", func(t *testing.T) {
		ctx := t.Context()
		svc := New(&fakeOrderStore{}, &fakePaymentService{})

		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Nil(t, err)
	})

	t.Run("return error on failed create query", func(t *testing.T) {
		ctx := t.Context()
		svc := New(&fakeOrderStore{
			errorOnInsertOrder: fmt.Errorf("error"),
		}, &fakePaymentService{})

		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Error(t, err)
	})

	t.Run("handle idempotency correctly", func(t *testing.T) {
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
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Nil(t, err)

		assert.Equal(t, 1, int(o.createOrderCallsFreq["1"]), "create order with the same idempotency should be called only once")
	})
}
