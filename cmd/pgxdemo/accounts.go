package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Account struct {
	ID           int64     `db:"id"`
	Email        string    `db:"email"`
	BalanceCents int64     `db:"balance_cents"`
	CreatedAt    time.Time `db:"created_at"`
	Name         string    `db:"name"`
}

func CreateAccount(ctx context.Context, pool *pgxpool.Pool, email string, cents int64) (int64, error) {
	var id int64
	err := pool.QueryRow(ctx,
		`INSERT INTO accounts (email, balance_cents) VALUES ($1, $2) RETURNING id`,
		email, cents).Scan(&id)
	if err != nil {
		return  0, fmt.Errorf("create account: %v", err)
	}
	return id, nil
}

func GetAccount(ctx context.Context, pool *pgxpool.Pool, id int64) (Account, error) {
	rows, _ := pool.Query(ctx,
		`SELECT id, email, balance_cents, created_at, name FROM accounts
		WHERE id = $1`, id)
	account, err := pgx.CollectOneRow(rows, pgx.RowToStructByName[Account])
	if errors.Is(err, pgx.ErrNoRows) {
		return  Account{}, fmt.Errorf("Account %d not found: %w", id, err)
	}

	return account, nil
}

func ListAccounts(ctx context.Context, pool *pgxpool.Pool) ([]Account, error) {
	rows, _ := pool.Query(ctx,
		`SELECT id, email, balance_cents, created_at, name FROM accounts
		ORDER BY id`)
	return pgx.CollectRows(rows, pgx.RowToStructByName[Account])
}

func RenameAccount(ctx context.Context, pool *pgxpool.Pool, id int64, name string) (int64, error) {
	tag, err := pool.Exec(ctx, `UPDATE accounts SET name = $1 WHERE id = $2`, name, id)
	return  tag.RowsAffected(), err
}