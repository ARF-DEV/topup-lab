package store

import (
	"context"
)

var createOrdersTableQuery = `
	CREATE TABLE IF NOT EXISTS orders (
		id BIGSERIAL PRIMARY KEY,
		user_id INTEGER not null,
		game_id INTEGER not null,
		status VARCHAR not null,
		idempotency_key TEXT not null UNIQUE,	
		created_at TIMESTAMPTZ not null,
		updated_at TIMESTAMPTZ
	);`

var dropOrdersTableQuery = `
	DROP TABLE IF EXISTS orders;
	`

var createPaymentsTableQuery string = `
	CREATE TABLE IF NOT EXISTS payments (
		id BIGSERIAL PRIMARY KEY,
		order_id INTEGER not null,
		status VARCHAR not null,
		provider_ref TEXT not null UNIQUE,	
		created_at TIMESTAMPTZ not null,
		updated_at TIMESTAMPTZ
	);`

var dropPaymentsTableQuery = `
	DROP TABLE IF EXISTS payments;
	`

func (store *Storage) Init(ctx context.Context) error {
	queries := []string{
		createOrdersTableQuery,
		createPaymentsTableQuery,
	}
	return store.execQueries(ctx, queries)
}

func (store *Storage) Drop(ctx context.Context) error {
	queries := []string{
		dropOrdersTableQuery,
		dropPaymentsTableQuery,
	}
	return store.execQueries(ctx, queries)
}

func (store *Storage) execQueries(ctx context.Context, queries []string) error {
	for _, q := range queries {
		_, err := store.pgPlatform.Exec(ctx, q, nil)
		if err != nil {
			return err
		}
	}
	return nil
}
