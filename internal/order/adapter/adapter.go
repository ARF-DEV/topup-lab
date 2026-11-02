package adapter

import (
	"context"

	"github.com/arf-dev/topup-lab/internal/payment"
)

type paymentServicePort interface {
	CreatePayment(ctx context.Context, cmd payment.CreatePaymentCommand) error
}
type PaymentServiceAdapter struct {
	paymentSvc paymentServicePort
}

func New(paymentSvc paymentServicePort) PaymentServiceAdapter {
	return PaymentServiceAdapter{
		paymentSvc: paymentSvc,
	}
}

func (p *PaymentServiceAdapter) CreatePayment(ctx context.Context, userID int64, orderID int64, idempotencyKey string) (int, error) {
	err := p.paymentSvc.CreatePayment(ctx, payment.CreatePaymentCommand{
		UserID:  userID,
		OrderID: orderID,
	})
	if err != nil {
		return 0, err
	}
	return 0, nil
}
