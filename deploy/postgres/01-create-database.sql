-- Run one, when Postgres data volume is first created.
-- One database per service, each service owns its data.

CREATE DATABASE iam;
CREATE DATABASE wallet;
CREATE DATABASE transfer;
CREATE DATABASE dev;

ALTER DATABASE iam SET timezone TO 'UTC';
ALTER DATABASE wallet SET timezone TO 'UTC';
ALTER DATABASE transfer SET timezone TO 'UTC';

\connect postgres
CREATE EXTENSION IF NOT EXISTS pg_cron;

ALTER SYSTEM SET cron.timezone = 'UTC';
SELECT pg_reload_conf();

SELECT cron.schedule_in_database(
       'create-next-year-ledger-partitions',
       '0 23 31 12 *',
       'SELECT public.create_next_year_ledger_partitions();',
       'wallet'
);

SELECT cron.schedule_in_database(
       'fold-account-month-balance',
       '10 0 1 * *',
       $$
       SELECT public.fold_account_month_balance(
           (date_trunc('month', now() AT TIME ZONE 'UTC') - INTERVAL '2 months')::date
       );
       $$,
       'wallet'
);