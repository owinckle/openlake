package storage

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{pool: pool}
}

func (s *PostgresStore) InsertEvent(
	ctx context.Context,
	eventType string,
	userID string,
	amount float64,
) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO events (event_type, user_id, amount)
		VALUES ($1, $2, $3)`,
		eventType,
		userID,
		amount,
	)

	return err
}

func NewPostgresPool(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, connString)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}
