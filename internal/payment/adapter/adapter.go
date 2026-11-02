package adapter

import (
	"context"

	"github.com/shopspring/decimal"
)

type PaymentProviderNoOp struct{}

func New() PaymentProviderNoOp {
	return PaymentProviderNoOp{}
}

func (pp *PaymentProviderNoOp) InitiatePayment(ctx context.Context, amount decimal.Decimal) (string, error) {
	return "", nil
}
