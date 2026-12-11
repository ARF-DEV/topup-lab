package adapter

import (
	"context"
	"uuid"

	"github.com/shopspring/decimal"
)

type PaymentProviderNoOp struct{}

func New() PaymentProviderNoOp {
	return PaymentProviderNoOp{}
}

func (pp *PaymentProviderNoOp) InitiatePayment(ctx context.Context, idempotencyKey string, amount decimal.Decimal) (string, error) {
	refID := uuid.New()
	return refID.String(), nil
}
