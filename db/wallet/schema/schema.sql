CREATE TYPE entry_direction AS ENUM ('debit', 'credit');

CREATE TABLE IF NOT EXISTS accounts
(
    id             UUID                     DEFAULT uuidv7(),
    owner_id       UUID,
    name           VARCHAR(10)     NOT NULL CHECK ( name <> '' ),
    currency       VARCHAR(3)      NOT NULL CHECK ( currency ~ '^[A-Z]{3}$' ),
    normal_balance entry_direction NOT NULL,
    created_at     TIMESTAMPTZ     NOT NULL DEFAULT now(),
    PRIMARY KEY (id),
    UNIQUE (id, currency)
);
CREATE INDEX IF NOT EXISTS accounts_owner_id_index ON accounts (owner_id);

CREATE TABLE IF NOT EXISTS account_month_balances
(
    account_id  UUID   NOT NULL PRIMARY KEY REFERENCES accounts (id),
    balance     BIGINT NOT NULL DEFAULT 0, -- sum of entries before as_of_month
    as_of_month DATE   NOT NULL            -- first day (UTC) of the first month not in balance
);

CREATE TABLE IF NOT EXISTS idempotency_records
(
    sender_account_id UUID        NOT NULL REFERENCES accounts (id),
    idempotency_key   UUID        NOT NULL,
    fingerprint       BYTEA       NOT NULL CHECK ( octet_length(fingerprint) = 32 ),
    transaction_id    BIGINT, -- NULL while the request is in progress in the same transaction
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (sender_account_id, idempotency_key)
);
CREATE INDEX IF NOT EXISTS idempotency_records_created_at_index ON idempotency_records (created_at);

CREATE TABLE IF NOT EXISTS transactions
(
    id          BIGINT       NOT NULL,
    description VARCHAR(512) NOT NULL,
    created_at  TIMESTAMPTZ  NOT NULL,
    PRIMARY KEY (id, created_at)
)
PARTITION BY RANGE (created_at);
CREATE INDEX IF NOT EXISTS transactions_created_index ON transactions (created_at);

CREATE TABLE IF NOT EXISTS entries
(
    id             BIGINT                 NOT NULL,
    transaction_id BIGINT                 NOT NULL,
    account_id     UUID                   NOT NULL,
    direction      public.entry_direction NOT NULL,
    amount         BIGINT                 NOT NULL CHECK (amount > 0),
    currency       VARCHAR(3)             NOT NULL,
    created_at     TIMESTAMPTZ            NOT NULL,
    PRIMARY KEY (id, created_at),
    FOREIGN KEY (account_id, currency) REFERENCES public.accounts (id, currency)
)
PARTITION BY RANGE (created_at);
CREATE INDEX IF NOT EXISTS entries_account_id_index ON entries (account_id, currency);
CREATE INDEX IF NOT EXISTS entries_account_created_index ON entries (account_id, created_at);
CREATE INDEX IF NOT EXISTS entries_transaction_id_index ON public.entries (transaction_id, created_at);