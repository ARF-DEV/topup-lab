package store

import (
	"context"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/order/app"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
	"github.com/shopspring/decimal"
)

type Storage struct {
	pgPlatform *postgres.PostgresPlatform
}

var _ app.OrderStorage = &Storage{}

func New(pgPlatform *postgres.PostgresPlatform) Storage {
	return Storage{
		pgPlatform: pgPlatform,
	}
}

var findOrdersQuery string = `
	SELECT 
	id, user_id, game_id, status, amount, idempotency_key, created_at, updated_at 
	FROM orders
	ORDER BY id desc
	OFFSET $1 LIMIT $2;`

func (st *Storage) FindOrders(ctx context.Context, page, size int) (orders []order.Order, err error) {
	offset := (page - 1) * size
	limit := size

	if err = st.pgPlatform.Find(ctx, findOrdersQuery, &orders, offset, limit); err != nil {
		return
	}
	return
}

var countOrdersQuery string = `
	SELECT COUNT(*) FROM orders;
	`

func (st *Storage) CountOrders(ctx context.Context) (int, error) {
	count := uint64(0)

	if err := st.pgPlatform.Get(ctx, countOrdersQuery, &count); err != nil {
		return 0, err
	}

	return int(count), nil
}

var insertOrderQuery string = `
	INSERT INTO orders (user_id, game_id, idempotency_key, status, amount) VALUES ($1, $2, $3, $4, $5) 
	ON CONFLICT (user_id, idempotency_key) DO NOTHING;
	`

func (st *Storage) InsertOrder(ctx context.Context, userID int64, gameID int64, status order.OrderStatus, idempotencyKey string, amount decimal.Decimal) (bool, error) {
	r, err := st.pgPlatform.Exec(ctx, insertOrderQuery, userID, gameID, idempotencyKey, status, amount)
	if err != nil {
		return false, err
	}
	c, err := r.RowsAffected()
	if err != nil {
		return false, err
	}
	return c == 1, nil
}

var getOrderWithIdempotencyKeyQuery string = `
	SELECT 
	id, user_id, game_id, status, idempotency_key, created_at, updated_at, amount
	FROM orders
	WHERE idempotency_key = $1
	AND user_id = $2
	LIMIT 1;
	`

func (st *Storage) GetOrderWithIdempotencyKey(ctx context.Context, userID int64, idempotencyKey string) (or order.Order, err error) {
	err = st.pgPlatform.Get(ctx, getOrderWithIdempotencyKeyQuery, &or, idempotencyKey, userID)
	return
}

var updateOrderQuery string = `
	UPDATE orders
	set
	updated_at = now(),
	status = $2 
	where id = $1`

func (st *Storage) UpdateOrderStatus(ctx context.Context, id int64, status order.OrderStatus) (bool, error) {
	r, err := st.pgPlatform.Exec(ctx, updateOrderQuery, id, status)
	if err != nil {
		return false, err
	}
	c, err := r.RowsAffected()
	if err != nil {
		return false, err
	}
	return c == 1, nil
}
