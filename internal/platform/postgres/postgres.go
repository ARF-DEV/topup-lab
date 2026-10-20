package postgres

import (
	"context"
	"database/sql"

	_ "github.com/lib/pq"

	"github.com/jmoiron/sqlx"
)

type PostgresPlatform struct {
	db *sqlx.DB
}

func Open(ctx context.Context, connString string) (PostgresPlatform, error) {
	db, err := sqlx.ConnectContext(ctx, "postgres", connString)
	if err != nil {
		return PostgresPlatform{}, err
	}

	pg := PostgresPlatform{
		db: db,
	}

	return pg, nil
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
