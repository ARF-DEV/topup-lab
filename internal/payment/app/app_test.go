package app

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
	"uuid"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

type fakePaymentProvider struct {
	paymentMap map[string]string
	failStates []bool
	stateID    int
	failed     bool
	calls      []string
}

func (pp *fakePaymentProvider) InitiatePayment(ctx context.Context, idempotencyKey string, amount decimal.Decimal, duration time.Duration) (string, time.Time, error) {
	pp.calls = append(pp.calls, "initiate_payment")
	if pp.paymentMap == nil {
		pp.paymentMap = map[string]string{}
	}
	if v, ok := pp.paymentMap[idempotencyKey]; ok {
		return v, time.Time{}, nil
	}
	if len(pp.failStates) != 0 && (pp.stateID < len(pp.failStates) && pp.failStates[pp.stateID]) {
		pp.stateID++
		return "", time.Time{}, errors.New("fail state")
	}
	if pp.failed {
		return "", time.Time{}, fmt.Errorf("generic error")
	}
	pp.stateID++
	t := uuid.New()
	pp.paymentMap[idempotencyKey] = t.String()
	return t.String(), time.Now().Add(duration), nil
}

type paymentKey struct {
	userID  int64
	orderID int64
}
type fakePaymentStore struct {
	store      map[paymentKey]payment.Payment
	failStates []bool // false will succeed true will return error
	stateID    int
	failed     bool
	calls      []string
}

func (ps *fakePaymentStore) FindDanglingPayments(ctx context.Context, limits int64) ([]payment.Payment, error) {
	return nil, nil
}

func (ps *fakePaymentStore) UpdateOnError(ctx context.Context, userID int64, orderID int64, err error) error {
	if err == nil {
		return fmt.Errorf("err cannot be nil")
	}
	ps.calls = append(ps.calls, "update_on_error")
	return nil
}

func (ps *fakePaymentStore) InsertPayment(ctx context.Context, userID int64, orderID int64, refID *string, amount decimal.Decimal, status payment.PaymentStatus, expiredAt *time.Time) (bool, error) {
	ps.calls = append(ps.calls, "insert_payment")
	if ps.store == nil {
		ps.store = map[paymentKey]payment.Payment{}
	}
	if len(ps.failStates) != 0 && (ps.stateID < len(ps.failStates) && ps.failStates[ps.stateID]) {
		ps.stateID++
		return false, errors.New("fail state")
	}
	if ps.failed {
		return false, errors.New("generic error")
	}
	if p, exists := ps.store[paymentKey{userID, orderID}]; exists {
		if p.Status == string(payment.PaymentStatusInit) && p.ProviderRef == nil {
			p.Status = string(status)
			p.ProviderRef = refID
			ps.store[paymentKey{userID, orderID}] = p
			return true, nil
		}
		return false, nil
	}
	ps.store[paymentKey{userID, orderID}] = payment.Payment{
		UserID:      userID,
		OrderID:     orderID,
		ProviderRef: refID,
		Amount:      amount,
		Status:      string(status),
	}
	ps.stateID++
	return true, nil
}

func TestCreatePayment(t *testing.T) {
	t.Run("successfully creating payment", func(t *testing.T) {
		ctx := t.Context()
		fStore := fakePaymentStore{}
		fProvider := fakePaymentProvider{}
		svc := New(&fProvider, &fStore)
		amount, _ := decimal.NewFromString("1000")
		idemKey := uuid.New().String()

		err := svc.CreatePayment(ctx, payment.CreatePaymentCommand{
			UserID:         1,
			OrderID:        2,
			Amount:         amount,
			IdempotencyKey: idemKey,
		})

		assert.Nil(t, err)
		assert.Len(t, fStore.store, 1)
		assert.Contains(t, fProvider.calls, "initiate_payment", "initiate payment is called")
		assert.Contains(t, fStore.calls, "insert_payment", "insert payment is called")
		p := fStore.store[paymentKey{1, 2}]
		assert.Equal(t, int64(1), p.UserID)
		assert.Equal(t, int64(2), p.OrderID)
		assert.Equal(t, decimal.RequireFromString("1000"), p.Amount)
		assert.Equal(t, "PENDING", p.Status)
	})

	t.Run("InitiatePayment Failed", func(t *testing.T) {
		ctx := t.Context()
		fProvider := fakePaymentProvider{
			failed: true,
		}
		fStore := fakePaymentStore{}
		svc := New(&fProvider, &fStore)
		amount, _ := decimal.NewFromString("1000")
		idemKey := uuid.New().String()
		err := svc.CreatePayment(ctx, payment.CreatePaymentCommand{
			UserID:         1,
			OrderID:        2,
			Amount:         amount,
			IdempotencyKey: idemKey,
		})

		assert.Contains(t, fProvider.calls, "initiate_payment", "initiate payment is called")
		assert.Contains(t, fStore.calls, "insert_payment", "insert payment is called")
		assert.ErrorIs(t, err, payment.ErrPaymentInitiation)
	})

	t.Run("Insert Payment Failed", func(t *testing.T) {
		ctx := t.Context()
		fProvider := fakePaymentProvider{}
		fStore := fakePaymentStore{
			failed: true,
		}
		svc := New(&fProvider, &fStore)
		amount, _ := decimal.NewFromString("1000")
		idemKey := uuid.New().String()
		err := svc.CreatePayment(ctx, payment.CreatePaymentCommand{
			UserID:         1,
			OrderID:        2,
			Amount:         amount,
			IdempotencyKey: idemKey,
		})
		assert.Contains(t, fStore.calls, "insert_payment", "insert payment is called")
		assert.ErrorIs(t, err, payment.ErrInternalServer)
	})
}
