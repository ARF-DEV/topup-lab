package postgres

import (
	"context"
	"database/sql"
	"time"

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
	db.SetMaxOpenConns(20) // Must be far less than PostgreSQL's max_connections (100)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(time.Hour)

	pg := PostgresPlatform{
		db: db,
	}

	return pg, nil
}

func (pg *PostgresPlatform) Close(ctx context.Context) error {
	return pg.db.Close()
}

// Ping reports whether the database is reachable.
func (pg *PostgresPlatform) Ping(ctx context.Context) error {
	return pg.db.PingContext(ctx)
}

func (pg *PostgresPlatform) Get(ctx context.Context, query string, dst any, args ...any) error {
	return pg.db.GetContext(ctx, dst, query, args...)
}

func (pg *PostgresPlatform) Find(ctx context.Context, query string, dst any, args ...any) error {
	return pg.db.SelectContext(ctx, dst, query, args...)
}

func (pg *PostgresPlatform) Exec(ctx context.Context, query string, args ...any) (sql.Result, error) {
	return pg.db.ExecContext(ctx, query, args...)
}
