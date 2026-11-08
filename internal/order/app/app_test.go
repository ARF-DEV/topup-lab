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

type userIDIdempSet struct {
	userID int64
	idemp  string
}
type fakeOrderStore struct {
	userIDIdempSet    map[userIDIdempSet]order.Order
	insertErrorStates []error // record error state on insert n'th call
	insertErrorID     int
}

func (o *fakeOrderStore) recordOrderCreate(userID int64, gameID int64, idempotencyKey string, status order.OrderStatus) {
	if o.userIDIdempSet == nil {
		o.userIDIdempSet = map[userIDIdempSet]order.Order{}
	}
	o.userIDIdempSet[userIDIdempSet{userID: userID, idemp: idempotencyKey}] = order.Order{UserID: userID, IdempotencyKey: idempotencyKey, Status: status, GameID: gameID}
}

func (o *fakeOrderStore) FindOrders(ctx context.Context, page int, size int) ([]order.Order, error) {
	return nil, nil
}

func (o *fakeOrderStore) CountOrders(ctx context.Context, page int, size int) (int, error) {
	return 0, nil
}

func (o *fakeOrderStore) GetOrderWithIdempotencyKey(ctx context.Context, userID int64, idempotencyKey string) (order.Order, error) {
	or, ok := o.userIDIdempSet[userIDIdempSet{userID, idempotencyKey}]
	if ok {
		return or, nil
	}
	return order.Order{}, sql.ErrNoRows
}

func (o *fakeOrderStore) InsertOrder(ctx context.Context, userID int64, gameID int64, status order.OrderStatus, idempotencyKey string) (bool, error) {
	defer func() {
		o.insertErrorID++
	}()
	if len(o.insertErrorStates) > 0 {
		e := o.insertErrorStates[o.insertErrorID]
		if e != nil {
			return false, e
		}
	}
	or, ok := o.userIDIdempSet[userIDIdempSet{userID, idempotencyKey}]
	if ok {
		o.recordOrderCreate(or.UserID, or.GameID, or.IdempotencyKey, status)
		return false, nil
	}
	o.recordOrderCreate(userID, gameID, idempotencyKey, status)
	return true, nil
}

type fakePaymentService struct {
	createPaymentCallFreq map[int]int
}

func (p *fakePaymentService) CreatePayment(ctx context.Context, userID, orderID int64, idempotencyKey string, amount decimal.Decimal) (int, error) {
	if p.createPaymentCallFreq == nil {
		p.createPaymentCallFreq = map[int]int{}
	}
	p.createPaymentCallFreq[int(orderID)]++

	return 0, nil
}

func TestCreateOrder(t *testing.T) {
	t.Run("success creating an order", func(t *testing.T) {
		ctx := t.Context()
		o := fakeOrderStore{}
		svc := New(&o, &fakePaymentService{})

		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Nil(t, err)

		or := o.userIDIdempSet[userIDIdempSet{int64(singleUserID), "1"}]
		assert.Equal(t, int64(1), or.GameID)
		assert.Equal(t, order.Pending, or.Status)
	})

	t.Run("return error on failed create query", func(t *testing.T) {
		ctx := t.Context()
		svc := New(&fakeOrderStore{
			insertErrorStates: []error{fmt.Errorf("error")},
		}, &fakePaymentService{})

		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Error(t, err)
	})
}
