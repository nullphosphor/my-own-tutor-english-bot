package repository

import (
	"context"
	"fmt"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Pool struct {
	*pgxpool.Pool
}

func NewPool(ctx context.Context, databaseURL string) (*Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		log.Println(err)
		return nil, fmt.Errorf("cannot create pool: %w", err)
	}

	// Uncomment if you run it without a VPN.
	// if err := pool.Ping(ctx); err != nil {
	// 	log.Println(err)
	// 	return nil, fmt.Errorf("pool ping: %w", err)
	// }

	return &Pool{pool}, nil
}
