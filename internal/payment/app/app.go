package app

import (
	"context"
	"uuid"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/arf-dev/topup-lab/internal/platform/logging"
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
		logging.FromContext(ctx).Error().Err(err).Int64("user_id", cmd.UserID).Int64("order_id", cmd.OrderID).Msg("payment: insert payment")
		return payment.ErrInternalServer
	}
	if !isAffected {
		logging.FromContext(ctx).Info().Int64("user_id", cmd.UserID).Int64("order_id", cmd.OrderID).Msg("payment: already exists")
		return nil
	}
	// generate its own id instead of using idempotencyKey,
	// so user can't trigger the same payment process
	initID := uuid.New().String()
	refID, err := svc.paymentProvider.InitiatePayment(ctx, initID, cmd.Amount)
	if err != nil {
		logging.FromContext(ctx).Error().Err(err).Int64("order_id", cmd.OrderID).Msg("payment: initiate with provider")
		return payment.ErrPaymentInitiation
	}

	// TODO: create update payment methods
	_, err = svc.store.InsertPayment(ctx, cmd.UserID, cmd.OrderID, &refID, cmd.Amount, payment.PaymentStatusPending)
	if err != nil {
		logging.FromContext(ctx).Error().Err(err).Int64("user_id", cmd.UserID).Int64("order_id", cmd.OrderID).Msg("payment: mark payment pending")
		return payment.ErrInternalServer
	}

	return nil
}
