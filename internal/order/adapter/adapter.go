package adapter

import (
	"context"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/shopspring/decimal"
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

func (p *PaymentServiceAdapter) CreatePayment(ctx context.Context, userID int64, orderID int64, idempotencyKey string, amount decimal.Decimal) (int, error) {
	err := p.paymentSvc.CreatePayment(ctx, payment.CreatePaymentCommand{
		UserID:         userID,
		OrderID:        orderID,
		Amount:         amount,
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		return 0, err
	}
	return 0, nil
}
