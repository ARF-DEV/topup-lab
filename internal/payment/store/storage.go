package store

import (
	"context"
	"time"

	"github.com/arf-dev/topup-lab/internal/payment"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
	"github.com/shopspring/decimal"
)

type Storage struct {
	pgPlatform *postgres.PostgresPlatform
}

func New(pgPlatform *postgres.PostgresPlatform) Storage {
	return Storage{
		pgPlatform: pgPlatform,
	}
}

// insert payment, if already inserted then update the provider_ref and status
var insertPaymentQuery string = `
		INSERT INTO payments (user_id, order_id, amount, status, provider_ref, created_at, expired_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7) ON CONFLICT (user_id, order_id) 
		DO UPDATE 
		SET 
		provider_ref = excluded.provider_ref, 
		status = excluded.status,
		expired_at = excluded.expired_at
		WHERE payments.provider_ref IS NULL 
		AND payments.expired_at IS NULL
		AND payments.status = $8 
		AND payments.status != excluded.status;
	`

func (store *Storage) InsertPayment(ctx context.Context, userID int64, orderID int64, providerRef *string, amount decimal.Decimal, status payment.PaymentStatus, expireAt *time.Time) (bool, error) {
	r, err := store.pgPlatform.Exec(
		ctx,
		insertPaymentQuery,
		userID, orderID, amount.String(), status, providerRef, time.Now(), expireAt, payment.PaymentStatusInit)
	if err != nil {
		return false, err
	}
	c, err := r.RowsAffected()
	if err != nil {
		return false, err
	}
	return c != 0, nil
}

const countPaymentsQuery = `SELECT COUNT(*) FROM payments;`

func (store *Storage) CountPayments(ctx context.Context) (int64, error) {
	count := int64(0)
	if err := store.pgPlatform.Get(ctx, countPaymentsQuery, &count); err != nil {
		return 0, err
	}

	return count, nil
}

const findPayments = `SELECT id, user_id, order_id, amount, status, provider_ref, created_at, expired_at FROM payments ORDER BY id OFFSET $1 LIMIT $2;`

func (store *Storage) FindPayments(ctx context.Context, page, size int64) ([]payment.Payment, error) {
	offset := (page - 1) * size
	payments := []payment.Payment{}
	if err := store.pgPlatform.Find(ctx, findPayments, &payments, offset, size); err != nil {
		return nil, err
	}

	return payments, nil
}
