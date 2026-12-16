package app

import (
	"context"
	"log"
	"uuid"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/shopspring/decimal"
)

type PaymentStore interface {
	InsertPayment(ctx context.Context, userID int64, orderID int64, providerRef *string, amount decimal.Decimal, status payment.PaymentStatus) (bool, error)
}
type PaymentProvider interface {
	InitiatePayment(ctx context.Context, idempotencyKey string, amount decimal.Decimal) (string, error)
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
	isAffected, err := svc.store.InsertPayment(ctx, cmd.UserID, cmd.OrderID, nil, cmd.Amount, payment.PaymentStatusInit)
	if err != nil {
		log.Printf("[payment][CreatePayment] InsertPayment: %v", err)
		return payment.ErrInternalServer
	}
	if !isAffected {
		log.Printf("[payment][CreatePayment] Payment already inserted: %v %v", cmd.UserID, cmd.OrderID)
		return nil
	}
	// generate its own id instead of using idempotencyKey,
	// so user can't trigger the same payment process
	initID := uuid.New().String()
	refID, err := svc.paymentProvider.InitiatePayment(ctx, initID, cmd.Amount)
	if err != nil {
		log.Printf("[payment][CreatePayment] InitiatePayment: %v", err)
		return payment.ErrPaymentInitiation
	}

	// TODO: create update payment methods
	_, err = svc.store.InsertPayment(ctx, cmd.UserID, cmd.OrderID, &refID, cmd.Amount, payment.PaymentStatusPending)
	if err != nil {
		log.Printf("[payment][CreatePayment] InsertPayment: %v", err)
		return payment.ErrInternalServer
	}

	return nil
}
