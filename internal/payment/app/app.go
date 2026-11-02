package app

import (
	"context"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/arf-dev/topup-lab/internal/payment/store"
)

type service struct {
	store *store.Storage
}

func New(store *store.Storage) service {
	return service{
		store: store,
	}
}

func (svc *service) ProcessPayment(ctx context.Context, cmd payment.ProcessPaymentCommand) error {
	return nil
}

func (svc *service) PaymentList(ctx context.Context, cmd payment.PaymentListCommand) error {
	return nil
}

func (svc *service) CreatePayment(ctx context.Context, cmd payment.CreatePaymentCommand) error {
	return nil
}
