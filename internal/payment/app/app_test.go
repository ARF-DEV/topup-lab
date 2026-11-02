package app

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"uuid"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

type fakePaymentProvider struct {
	paymentMap map[string]decimal.Decimal
	failed     bool
}

func (pp *fakePaymentProvider) InitiatePayment(ctx context.Context, amount decimal.Decimal) (string, error) {
	if pp.failed {
		return "", fmt.Errorf("generic error")
	}
	t := uuid.New()
	return t.String(), nil
}

type fakePaymentStore struct {
	store  []payment.Payment
	failed bool
}

func (ps *fakePaymentStore) InsertPayment(ctx context.Context, userID int64, orderID int64, refID string, amount decimal.Decimal) error {
	if ps.failed {
		return errors.New("generic error")
	}
	ps.store = append(ps.store, payment.Payment{
		UserID:      userID,
		OrderID:     orderID,
		ProviderRef: refID,
		Amount:      amount.String(),
	})
	return nil
}

func TestCreatePayment(t *testing.T) {
	t.Run("successfully creating payment", func(t *testing.T) {
		ctx := t.Context()
		fStore := fakePaymentStore{
			store: make([]payment.Payment, 0, 10),
		}
		svc := New(&fakePaymentProvider{}, &fStore)
		amount, _ := decimal.NewFromString("1000")

		err := svc.CreatePayment(ctx, payment.CreatePaymentCommand{
			UserID:  1,
			OrderID: 2,
			Amount:  amount,
		})
		assert.Nil(t, err)

		assert.Len(t, fStore.store, 1)
		p := fStore.store[0]
		assert.Equal(t, int64(1), p.UserID)
		assert.Equal(t, int64(2), p.OrderID)
		assert.Equal(t, "1000", p.Amount)
	})

	t.Run("InitiatePayment Failed", func(t *testing.T) {
		ctx := t.Context()
		fProvider := fakePaymentProvider{
			failed: true,
		}
		fStore := fakePaymentStore{
			store: make([]payment.Payment, 0, 10),
		}
		svc := New(&fProvider, &fStore)
		amount, _ := decimal.NewFromString("1000")
		err := svc.CreatePayment(ctx, payment.CreatePaymentCommand{
			UserID:  1,
			OrderID: 2,
			Amount:  amount,
		})
		assert.Error(t, err, payment.ErrPaymentInitiation)
	})

	t.Run("Insert Payment Failed", func(t *testing.T) {
		ctx := t.Context()
		fProvider := fakePaymentProvider{}
		fStore := fakePaymentStore{
			store:  make([]payment.Payment, 0, 10),
			failed: true,
		}
		svc := New(&fProvider, &fStore)
		amount, _ := decimal.NewFromString("1000")
		err := svc.CreatePayment(ctx, payment.CreatePaymentCommand{
			UserID:  1,
			OrderID: 2,
			Amount:  amount,
		})
		assert.Error(t, err, payment.ErrInternalServer)
	})
}
