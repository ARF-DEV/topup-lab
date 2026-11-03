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

var insertPaymentQuery string = `
		INSERT INTO payments (user_id, order_id, amount, status, provider_ref, created_at)
		VALUES ($1, $2, $3, $4, $5, $6);
	`

func (s *Storage) InsertPayment(ctx context.Context, userID int64, orderID int64, providerRef string, amount decimal.Decimal) error {
	_, err := s.pgPlatform.Exec(
		ctx,
		insertPaymentQuery,
		userID, orderID, amount.String(), payment.PaymentStatusPending, providerRef, time.Now())
	return err
}
