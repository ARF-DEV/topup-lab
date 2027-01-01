package payment

import (
	"errors"
	"time"

	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

var (
	ErrPaymentInitiation            = errors.New("failed payment initiation")
	ErrInternalServer               = errors.New("internal server error")
	ErrUpdatePaymentStatusToPending = errors.New("failed to update payment status to pending")
)

type PaymentStatus string

const (
	PaymentStatusInit    PaymentStatus = "INITIATE"
	PaymentStatusPending PaymentStatus = "PENDING"
)

type (
	ProcessPaymentRequest struct{}
	ProcessPaymentCommand struct{}
	ProcessPaymentQuery   struct{}
	PaymentListRequest    struct{}
	PaymentListCommand    struct{}
	PaymentListQuery      struct{}
	CreatePaymentCommand  struct {
		UserID         int64
		OrderID        int64
		Amount         decimal.Decimal
		IdempotencyKey string
	}

	Payment struct {
		ID          int64           `db:"id"`
		UserID      int64           `db:"user_id"`
		OrderID     int64           `db:"order_id"`
		Amount      decimal.Decimal `db:"amount"`
		Status      string          `db:"status"`
		ProviderRef *string         `db:"provider_ref"`
		CreatedAt   time.Time       `db:"created_at"`
		UpdatedAt   pq.NullTime     `db:"updated_at"`
		ExpiredAt   *time.Time      `db:"expired_at"`
		ErrorReason *string         `db:"error_reason"`
	}
)
