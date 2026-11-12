package port

import (
	"context"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/shopspring/decimal"
)

type paymentService interface {
	CreatePayment(ctx context.Context, cmd payment.CreatePaymentCommand) error
}

type PaymentServicePort struct {
	paymentSvc paymentService
}

func New(paymentSvc paymentService) PaymentServicePort {
	return PaymentServicePort{
		paymentSvc: paymentSvc,
	}
}

func (p *PaymentServicePort) CreatePayment(ctx context.Context, userID int64, orderID int64, idempotencyKey string, amount decimal.Decimal) (int, error) {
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
