-- name: CreateTransaction :one
INSERT INTO transactions(id, description, created_at)
SELECT id, $1, public.transaction_id_created_at(id)
FROM (SELECT public.transaction_next_id() AS id) AS next_transaction
RETURNING id, created_at;

-- name: CreateEntry :one
INSERT INTO entries(transaction_id, account_id, direction, amount, currency, created_at)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id;