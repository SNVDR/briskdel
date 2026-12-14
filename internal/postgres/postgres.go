package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	var err error
	pool, err := pgxpool.New(ctx, "postgres://briskdel:4321@localhost:5433/briskdel_db?sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf("can't create pgx pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return pool, nil
}
