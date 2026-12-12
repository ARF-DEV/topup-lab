package order

import (
	"time"

	"github.com/lib/pq"
	"github.com/shopspring/decimal"
)

type OrderStatus string

const (
	Initiated OrderStatus = "INITIATED"
	Pending   OrderStatus = "PENDING"
	Paid      OrderStatus = "PAID"
	Failed    OrderStatus = "FAILED"
	Cancelled OrderStatus = "CANCELLED"
)

type (
	CreateOrderCommand struct {
		Amount         decimal.Decimal
		GameID         int64
		IdempotencyKey string
	}
	CreateOrderRequest struct {
		Amount         decimal.Decimal `json:"amount"`
		GameID         int64           `json:"game_id"`
		IdempotencyKey string          `header:"X-Idempotency-Key"` // TODO: would be nice if we had a generic parse function for header, query, and body
	}

	OrderListDto struct {
		Page int64 `json:"page"`
		Size int64 `json:"size"`
	}
	OrderListCommand struct {
		Page int64
		Size int64
	}
	OrderListResult struct {
		Items []OrderResult `json:"items"`
		Meta  MetaData      `json:"meta_data"`
	}
	OrderResult struct {
		ID        int64       `json:"id"`
		Status    OrderStatus `json:"status"`
		CreatedAt time.Time   `json:"created_at"`
		UpdatedAt pq.NullTime `json:"updated_at"`
	}
	MetaData struct {
		Page      int64 `json:"page"`
		Size      int64 `json:"size"`
		TotalPage int64 `json:"total_page"`
		TotalSize int64 `json:"total_size"`
	}
	Order struct {
		ID             int64           `db:"id"`
		UserID         int64           `db:"user_id"`
		GameID         int64           `db:"game_id"`
		Status         OrderStatus     `db:"status"`
		IdempotencyKey string          `db:"idempotency_key"`
		CreatedAt      time.Time       `db:"created_at"`
		UpdatedAt      pq.NullTime     `db:"updated_at"`
		Amount         decimal.Decimal `db:"amount"`
	}
)

func (cmd *CreateOrderCommand) IsEqual(order Order) bool {
	return cmd.Amount.Equal(order.Amount) && cmd.GameID == order.GameID && cmd.IdempotencyKey == order.IdempotencyKey
}

func (cmd *OrderListCommand) Normalized() {
	cmd.Page = max(1, cmd.Page)
	cmd.Size = max(1, cmd.Size)
}
