package store

import (
	"context"
)

var createOrdersTableQuery = `
	CREATE TABLE IF NOT EXISTS orders (
		id BIGSERIAL PRIMARY KEY,
		user_id INTEGER not null,
		game_id INTEGER not null,
		status VARCHAR not null CHECK (status IN ('PENDING', 'PAID', 'FAILED')),
	  amount VARCHAR not null CHECK (amount::decimal >= 0),
		idempotency_key TEXT not null,	
		created_at TIMESTAMPTZ not null default now(),
		updated_at TIMESTAMPTZ,
		UNIQUE (user_id, idempotency_key)
	);`

var dropOrdersTableQuery = `
	DROP TABLE IF EXISTS orders;
	`

func (store *Storage) Init(ctx context.Context) error {
	queries := []string{
		createOrdersTableQuery,
	}
	return store.execQueries(ctx, queries)
}

func (store *Storage) Drop(ctx context.Context) error {
	queries := []string{
		dropOrdersTableQuery,
	}
	return store.execQueries(ctx, queries)
}

func (store *Storage) execQueries(ctx context.Context, queries []string) error {
	for _, q := range queries {
		_, err := store.pgPlatform.Exec(ctx, q)
		if err != nil {
			return err
		}
	}
	return nil
}
