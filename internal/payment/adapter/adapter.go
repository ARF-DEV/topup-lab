package adapter

import (
	"context"
	"time"
	"uuid"

	"github.com/shopspring/decimal"
)

type PaymentProviderNoOp struct{}

func New() PaymentProviderNoOp {
	return PaymentProviderNoOp{}
}

func (pp *PaymentProviderNoOp) InitiatePayment(ctx context.Context, idempotencyKey string, amount decimal.Decimal, duration time.Duration) (string, time.Time, error) {
	refID := uuid.New()
	return refID.String(), time.Now().Add(duration), nil
}
