-- name: CreateAccount :one
INSERT INTO accounts (email, balance_cents)
VALUES ($1, $2)
RETURNING *;

-- name: GetAccount :one
SELECT * FROM accounts WHERE id = $1;

-- name: ListAccounts :many
SELECT * FROM accounts ORDER BY id;

-- name: DebitAccount :execrows
UPDATE accounts
SET balance_cents = balance_cents - sqlc.arg(amount)
WHERE id = sqlc.arg(id) AND balance_cents >= sqlc.arg(amount);

-- name: CreditAccount :execrows
UPDATE accounts
SET balance_cents = balance_cents + sqlc.arg(amount)
WHERE id = sqlc.arg(id);

-- name: SearchAccounts :many
SELECT * FROM accounts
WHERE (sqlc.narg(email)::text IS NULL OR email = sqlc.narg(email))
AND (sqlc.narg(min_balance)::bigint IS NULL OR balance_cents >= sqlc.narg(min_balance))
ORDER BY id;