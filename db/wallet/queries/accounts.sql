-- name: CreateAccount :one
INSERT INTO accounts(owner_id, name, currency, normal_balance)
VALUES ($1, $2, $3, $4)
RETURNING id;

-- name: BatchGetAccounts :many
SELECT id, owner_id, name, currency, normal_balance, created_at
FROM accounts
WHERE id = ANY (@ids::UUID[]);

-- name: ListAccountsByOwner :many
SELECT id, name, currency, normal_balance, created_at
FROM accounts
WHERE owner_id = @owner_id::UUID
ORDER BY created_at;

-- name: GetAccountBalance :one
WITH cutoff AS MATERIALIZED (
    SELECT date_trunc('month', clock_timestamp() AT TIME ZONE 'UTC') + INTERVAL '1 month' AS next_month_start_utc
)
SELECT a.id,
       a.name,
       a.currency,
       (coalesce(b.balance, 0) + coalesce(sum(CASE WHEN e.direction = a.normal_balance THEN e.amount ELSE -e.amount END), 0))::BIGINT AS balance
FROM accounts a
CROSS JOIN cutoff c
LEFT JOIN account_month_balances b ON b.account_id = a.id
LEFT JOIN entries e
    ON e.account_id = a.id
    AND e.created_at >= (coalesce(b.as_of_month, date_trunc('month', a.created_at AT TIME ZONE 'UTC')::date)::timestamp AT TIME ZONE 'UTC')
    AND e.created_at < (c.next_month_start_utc AT TIME ZONE 'UTC')
WHERE a.id = @account_id::UUID
GROUP BY a.id, b.balance, b.as_of_month, c.next_month_start_utc;