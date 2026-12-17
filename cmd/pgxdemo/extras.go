package main

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// run makes the email unique for every run
func Extras(ctx context.Context, pool *pgxpool.Pool, run int64) error {
	b := &pgx.Batch{}

	for _, p := range []string{"a", "b"} {
		b.Queue(`INSERT INTO accounts (email) VALUES ($1)`,
			fmt.Sprintf("%s-%d", p, run))
	}

	if err := pool.SendBatch(ctx, b).Close(); err != nil {
		return fmt.Errorf("batch: %w", err)
	}

	rows := [][]any{
			
	}
}