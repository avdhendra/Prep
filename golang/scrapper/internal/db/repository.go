package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the interface for data storage.
type Repository interface {
	Save(ctx context.Context, data interface{}) error
	Close()
}

// PostgresRepository is a concrete implementation of Repository.
type PostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresRepository(connStr string) (*PostgresRepository, error) {
	pool, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		return nil, err
	}
	return &PostgresRepository{pool: pool}, nil
}

func (r *PostgresRepository) Save(ctx context.Context, data interface{}) error {
	// TODO: Implement saving logic based on data type
	return nil
}

func (r *PostgresRepository) Close() {
	r.pool.Close()
}
