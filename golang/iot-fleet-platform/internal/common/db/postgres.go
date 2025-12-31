package db

import (
	"context"
	"fmt"
	"os"
	"time"
	"github.com/jackc/pgx/v5/pgxpool"
)

func MustPool(ctx context.Context, host, port, user, pass, db string) *pgxpool.Pool {
	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable", user, pass, host, port, db)
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil { panic(err) }
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second); defer cancel()
	if err := pool.Ping(ctx); err != nil { panic(err) }
	return pool
}
