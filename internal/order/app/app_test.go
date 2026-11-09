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

	getOrderErrorStates []error // record error state on insert n'th call
	getErrorID          int

	findOrderErrorStates []error
	findOrderErrorID     int

	countOrderErrorStates []error
	countOrderErrorID     int
}

func (o *fakeOrderStore) recordOrderCreate(userID int64, gameID int64, idempotencyKey string, status order.OrderStatus) {
	if o.userIDIdempSet == nil {
		o.userIDIdempSet = map[userIDIdempSet]order.Order{}
	}
	o.userIDIdempSet[userIDIdempSet{userID: userID, idemp: idempotencyKey}] = order.Order{UserID: userID, IdempotencyKey: idempotencyKey, Status: status, GameID: gameID}
}

func (o *fakeOrderStore) FindOrders(ctx context.Context, page int, size int) ([]order.Order, error) {
	defer func() {
		o.findOrderErrorID++
	}()
	if len(o.findOrderErrorStates) > 0 {
		e := o.findOrderErrorStates[o.findOrderErrorID]
		if e != nil {
			return nil, e
		}
	}
	l := []order.Order{}
	for _, v := range o.userIDIdempSet {
		l = append(l, v)
	}
	offset := (page - 1) * size

	return l[offset:min(len(l), offset+size)], nil
}

func (o *fakeOrderStore) CountOrders(ctx context.Context, page int, size int) (int, error) {
	defer func() {
		o.countOrderErrorID++
	}()
	if len(o.countOrderErrorStates) > 0 {
		e := o.countOrderErrorStates[o.countOrderErrorID]
		if e != nil {
			return 0, e
		}
	}
	l := []order.Order{}
	for _, v := range o.userIDIdempSet {
		l = append(l, v)
	}
	return len(l), nil
}

func (o *fakeOrderStore) GetOrderWithIdempotencyKey(ctx context.Context, userID int64, idempotencyKey string) (order.Order, error) {
	defer func() {
		o.getErrorID++
	}()
	if len(o.getOrderErrorStates) > 0 {
		e := o.getOrderErrorStates[o.getErrorID]
		if e != nil {
			return order.Order{}, e
		}
	}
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
	_, ok := o.userIDIdempSet[userIDIdempSet{userID, idempotencyKey}]
	if ok {
		return false, nil
	}
	o.recordOrderCreate(userID, gameID, idempotencyKey, status)
	return true, nil
}

type fakePaymentService struct {
	createPaymentCallFreq    map[int]int
	createPaymentErrorStates []error
	createPaymentID          int
}

func (p *fakePaymentService) CreatePayment(ctx context.Context, userID, orderID int64, idempotencyKey string, amount decimal.Decimal) (int, error) {
	defer func() {
		p.createPaymentID++
	}()
	if len(p.createPaymentErrorStates) > 0 {
		e := p.createPaymentErrorStates[p.createPaymentID]
		if e != nil {
			return 0, e
		}
	}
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
	t.Run("error on get order", func(t *testing.T) {
		ctx := t.Context()
		svc := New(&fakeOrderStore{
			getOrderErrorStates: []error{fmt.Errorf("error")},
		}, &fakePaymentService{})

		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Error(t, err)
	})
	t.Run("error on create payment", func(t *testing.T) {
		ctx := t.Context()
		svc := New(&fakeOrderStore{}, &fakePaymentService{
			createPaymentErrorStates: []error{fmt.Errorf("error")},
		})

		_, err := svc.CreateOrder(ctx, order.CreateOrderCommand{
			GameID:         1,
			IdempotencyKey: "1",
			Amount:         decimal.RequireFromString("1000"),
		})
		assert.Error(t, err)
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
		o := fakeOrderStore{
			findOrderErrorStates: []error{fmt.Errorf("error")},
		}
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
		o := fakeOrderStore{
			countOrderErrorStates: []error{fmt.Errorf("error")},
		}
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
