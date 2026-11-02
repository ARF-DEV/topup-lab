package app

import (
	"context"
	"log"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/shopspring/decimal"
)

type PaymentStore interface {
	InsertPayment(ctx context.Context, userID int64, orderID int64, providerRef string, amount decimal.Decimal) error
}
type PaymentProvider interface {
	InitiatePayment(ctx context.Context, amount decimal.Decimal) (string, error)
}

type service struct {
	store           PaymentStore
	paymentProvider PaymentProvider
}

func New(paymentProvider PaymentProvider, store PaymentStore) service {
	return service{
		store:           store,
		paymentProvider: paymentProvider,
	}
}

func (svc *service) ProcessPayment(ctx context.Context, cmd payment.ProcessPaymentCommand) error {
	return nil
}

func (svc *service) PaymentList(ctx context.Context, cmd payment.PaymentListCommand) error {
	return nil
}

func (svc *service) CreatePayment(ctx context.Context, cmd payment.CreatePaymentCommand) error {
	refID, err := svc.paymentProvider.InitiatePayment(ctx, cmd.Amount)
	if err != nil {
		log.Printf("[payment][CreatePayment] InitiatePayment: %v", err)
		return payment.ErrPaymentInitiation
	}

	err = svc.store.InsertPayment(ctx, cmd.UserID, cmd.OrderID, refID, cmd.Amount)
	if err != nil {
		log.Printf("[payment][CreatePayment] InsertPayment: %v", err)
		return payment.ErrInternalServer
	}

	return nil
}
