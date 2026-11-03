package store

import (
	"context"

	"github.com/arf-dev/topup-lab/internal/order"
	"github.com/arf-dev/topup-lab/internal/order/app"
	"github.com/arf-dev/topup-lab/internal/platform/postgres"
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
	id, user_id, game_id, status, idempotency_key, created_at, updated_at 
	FROM orders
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

func (st *Storage) CountOrders(ctx context.Context, page, size int) (int, error) {
	count := uint64(0)

	if err := st.pgPlatform.Get(ctx, countOrdersQuery, &count); err != nil {
		return 0, err
	}

	return int(count), nil
}

var insertOrderQuery string = `
	INSERT INTO orders (user_id, game_id, idempotency_key, status) VALUES ($1, $2, $3, $4) RETURNING id;
	`

func (st *Storage) InsertOrder(ctx context.Context, userID int64, gameID int64, idempotencyKey string) (int, error) {
	id := 0
	if err := st.pgPlatform.Get(ctx, insertOrderQuery, &id, userID, gameID, idempotencyKey, order.Pending); err != nil {
		return 0, err
	}
	return id, nil
}

var getOrderWithIdempotencyKeyQuery string = `
	SELECT 
	id, user_id, game_id, status, idempotency_key, created_at, updated_at 
	FROM orders
	WHERE idempotency_key = $1
	LIMIT 1;
	`

func (st *Storage) GetOrderWithIdempotencyKey(ctx context.Context, idempotencyKey string) (or order.Order, err error) {
	err = st.pgPlatform.Get(ctx, getOrderWithIdempotencyKeyQuery, &or, idempotencyKey)
	return
}
