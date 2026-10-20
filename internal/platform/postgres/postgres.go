package postgres

import (
	"context"
	"database/sql"

	"github.com/jmoiron/sqlx"
)

type PostgresPlatform struct {
	db *sqlx.DB
}

func (pg *PostgresPlatform) Close(ctx context.Context) error {
	return pg.db.Close()
}

func (pg *PostgresPlatform) Get(ctx context.Context, query string, dst any, args ...any) error {
	return pg.db.GetContext(ctx, dst, query, args...)
}

func (pg *PostgresPlatform) Find(ctx context.Context, query string, dst any, args ...any) error {
	return pg.db.SelectContext(ctx, dst, query, args...)
}

func (pg *PostgresPlatform) Exec(ctx context.Context, query string, dst any, args ...any) (sql.Result, error) {
	return pg.db.ExecContext(ctx, query, args...)
}
