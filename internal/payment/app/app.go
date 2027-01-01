package app

import (
	"context"
	"time"
	"uuid"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/arf-dev/topup-lab/internal/platform/logging"
	"github.com/shopspring/decimal"
)

type PaymentStore interface {
	InsertPayment(ctx context.Context, userID int64, orderID int64, providerRef *string, amount decimal.Decimal, status payment.PaymentStatus, expiredAt *time.Time) (bool, error)
	UpdateOnError(ctx context.Context, userID int64, orderID int64, err error) error
	FindDanglingPayments(ctx context.Context, limits int64) ([]payment.Payment, error)
}
type PaymentProvider interface {
	InitiatePayment(ctx context.Context, idempotencyKey string, amount decimal.Decimal, duration time.Duration) (string, time.Time, error)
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

func (svc *service) StartReconcile(ctx context.Context) {
	payments, err := svc.store.FindDanglingPayments(ctx, 100)
	if err != nil {
		logging.FromContext(ctx).Error().Err(err).Msgf("error when finding dangling payments")
		return
	}

	for _, p := range payments {
		if p.ErrorReason == nil { // the FindDanglingPayments should already handles this but just incase
			continue
		}
		logging.FromContext(ctx).Info().Int64("id", p.ID).Str("error_reason", *p.ErrorReason).Msg("reconciling payment")
		initID := uuid.New().String()
		refID, expiredAt, err := svc.paymentProvider.InitiatePayment(ctx, initID, p.Amount, time.Minute*30)
		if err != nil {
			logging.FromContext(ctx).Error().Err(err).Int64("order_id", p.OrderID).Msg("payment reconcile: initiate with provider")
			err = svc.store.UpdateOnError(ctx, p.UserID, p.OrderID, err)
			if err != nil {
				logging.FromContext(ctx).Error().Err(err).Int64("order_id", p.OrderID).Msg("payment reconcile: fail to do UpdateOnError")
			}
			continue
		}

		_, err = svc.store.InsertPayment(ctx, p.UserID, p.OrderID, &refID, p.Amount, payment.PaymentStatusPending, &expiredAt)
		if err != nil {
			logging.FromContext(ctx).Error().Err(err).Int64("user_id", p.UserID).Int64("order_id", p.OrderID).Msg("payment reconcile: mark payment pending")
			err = svc.store.UpdateOnError(ctx, p.UserID, p.OrderID, err)
			if err != nil {
				logging.FromContext(ctx).Error().Err(err).Int64("order_id", p.OrderID).Msg("payment reconcile: fail to do UpdateOnError")
			}
			continue
		}
	}
	logging.FromContext(ctx).Info().Msg("finished reconcile payments")
}

func (svc *service) ProcessPayment(ctx context.Context, cmd payment.ProcessPaymentCommand) error {
	return nil
}

func (svc *service) PaymentList(ctx context.Context, cmd payment.PaymentListCommand) error {
	return nil
}

func (svc *service) CreatePayment(ctx context.Context, cmd payment.CreatePaymentCommand) error {
	isAffected, err := svc.store.InsertPayment(ctx, cmd.UserID, cmd.OrderID, nil, cmd.Amount, payment.PaymentStatusInit, nil)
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
	refID, expiredAt, err := svc.paymentProvider.InitiatePayment(ctx, initID, cmd.Amount, time.Minute*30)
	if err != nil {
		logging.FromContext(ctx).Error().Err(err).Int64("order_id", cmd.OrderID).Msg("payment: initiate with provider")
		err = svc.store.UpdateOnError(ctx, cmd.UserID, cmd.OrderID, err)
		if err != nil {
			logging.FromContext(ctx).Error().Err(err).Int64("order_id", cmd.OrderID).Msg("payment: fail to do UpdateOnError")
		} else {
			logging.FromContext(ctx).Debug().Int64("order_id", cmd.OrderID).Msg("payment: UpdateOnError success")
		}
		return payment.ErrPaymentInitiation
	}

	// TODO: create update payment methods
	_, err = svc.store.InsertPayment(ctx, cmd.UserID, cmd.OrderID, &refID, cmd.Amount, payment.PaymentStatusPending, &expiredAt)
	if err != nil {
		logging.FromContext(ctx).Error().Err(err).Int64("user_id", cmd.UserID).Int64("order_id", cmd.OrderID).Msg("payment: mark payment pending")
		err = svc.store.UpdateOnError(ctx, cmd.UserID, cmd.OrderID, err)
		if err != nil {
			logging.FromContext(ctx).Error().Err(err).Int64("order_id", cmd.OrderID).Msg("payment: fail to do UpdateOnError")
		}
		return payment.ErrUpdatePaymentStatusToPending
	}

	return nil
}
