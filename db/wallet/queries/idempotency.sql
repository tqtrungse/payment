-- name: CreateIdempotencyRecord :execrows
INSERT INTO idempotency_records(sender_account_id, idempotency_key, fingerprint)
VALUES ($1, $2, $3)
ON CONFLICT (sender_account_id, idempotency_key) DO NOTHING;

-- name: GetIdempotencyRecord :one
SELECT fingerprint, transaction_id
FROM idempotency_records
WHERE sender_account_id = $1 AND idempotency_key = $2;

-- name: CompleteIdempotencyRecord :exec
UPDATE idempotency_records
SET transaction_id = $3
WHERE sender_account_id = $1 AND idempotency_key = $2;