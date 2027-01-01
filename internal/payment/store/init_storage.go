package store

import (
	"context"
)

var createPaymentsTableQuery string = `
	CREATE TABLE IF NOT EXISTS payments (
		id BIGSERIAL PRIMARY KEY,
		user_id INTEGER not null,
		order_id INTEGER not null,
		amount VARCHAR not null CHECK (amount::decimal >= 0),
		status VARCHAR not null,
		provider_ref TEXT,	
		created_at TIMESTAMPTZ not null default now(),
		updated_at TIMESTAMPTZ,
		expired_at TIMESTAMPTZ,
		error_reason TEXT,
		UNIQUE (user_id, order_id),
		UNIQUE (provider_ref)
	);`

var dropPaymentsTableQuery = `
	DROP TABLE IF EXISTS payments;
	`

func (store *Storage) Init(ctx context.Context) error {
	queries := []string{
		createPaymentsTableQuery,
	}
	return store.execQueries(ctx, queries)
}

func (store *Storage) Drop(ctx context.Context) error {
	queries := []string{
		dropPaymentsTableQuery,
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
