package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// run makes the email unique for every run
func Extras(ctx context.Context, pool *pgxpool.Pool, run int64) error {
	b := &pgx.Batch{}

	for _, p := range []string{"a", "b"} {
		b.Queue(`INSERT INTO accounts (email) VALUES ($1)`,
			fmt.Sprintf("%s-%d@x.com", p, run))
	}

	if err := pool.SendBatch(ctx, b).Close(); err != nil {
		return fmt.Errorf("batch: %w", err)
	}

	rows := [][]any{
		{fmt.Sprintf("c-%d@x.com", run), int64(500)},
		{fmt.Sprintf("d-%d@x.com", run), int64(700)},
	}

	n, err := pool.CopyFrom(ctx, pgx.Identifier{"accounts"},
		[]string{"email", "balance_cents"}, pgx.CopyFromRows(rows))
	if err != nil {
		return fmt.Errorf("copy: %w", err)
	}
	fmt.Println("copied rows:", n)

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, "LISTEN account_events"); err != nil {
		return err
	}
	// Stop listening before the connection goes back to the pool.
	defer conn.Exec(context.Background(), "UNLISTEN *")
	if _, err := pool.Exec(ctx, "SELECT pg_notify('account_events', 'hello')"); err != nil {
		return err
	}
	
	waitCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	note, err := conn.Conn().WaitForNotification(waitCtx)
	if err != nil {
		return err
	}

	fmt.Println("notification:", note.Payload)
	return nil
}
