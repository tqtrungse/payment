-- Runtime privileges for wallet_role (inherited by wallet_app).
-- Trigger DDL (DROP/CREATE TRIGGER) stays with wallet_owner.

ALTER TABLE public.accounts OWNER TO wallet_owner;
ALTER TABLE public.transactions OWNER TO wallet_owner;
ALTER TABLE public.entries OWNER TO wallet_owner;
ALTER TABLE public.account_month_balances OWNER TO wallet_owner;

ALTER FUNCTION public.check_transaction_created_at() OWNER TO wallet_owner;
ALTER FUNCTION public.check_transaction_balanced() OWNER TO wallet_owner;
ALTER FUNCTION public.forbid_ledger_changes() OWNER TO wallet_owner;
ALTER FUNCTION public.create_ledger_month_partition(INTEGER) OWNER TO wallet_owner;
ALTER FUNCTION public.create_next_year_ledger_partitions() OWNER TO wallet_owner;
ALTER FUNCTION public.fold_account_month_balance(DATE) OWNER TO wallet_owner;

GRANT USAGE, CREATE ON SCHEMA public TO wallet_owner;
GRANT USAGE ON SCHEMA public TO wallet_role;

GRANT SELECT, INSERT ON public.accounts TO wallet_role;
GRANT SELECT, INSERT, UPDATE ON public.account_month_balances TO wallet_role;
GRANT SELECT, INSERT ON public.transactions TO wallet_role;
GRANT SELECT, INSERT ON public.entries TO wallet_role;

GRANT USAGE, SELECT ON SEQUENCE public.transaction_id_seq TO wallet_role;
GRANT USAGE, SELECT ON SEQUENCE public.entry_id_seq TO wallet_role;

-- Function ID / decode: Only the app runtime and the owner are permitted to use it.
REVOKE ALL ON FUNCTION public.transaction_next_id() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.entry_next_id() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.transaction_id_created_at(BIGINT) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.transaction_next_id() TO wallet_role, wallet_owner;
GRANT EXECUTE ON FUNCTION public.entry_next_id() TO wallet_role, wallet_owner;
GRANT EXECUTE ON FUNCTION public.transaction_id_created_at(BIGINT) TO wallet_role, wallet_owner;

-- Trigger functions: owner needs (run trigger), app calls indirectly so grant wallet_role.
REVOKE ALL ON FUNCTION public.check_transaction_created_at() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.check_transaction_balanced() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.forbid_ledger_changes() FROM PUBLIC;
REVOKE ALL ON FUNCTION public.fold_account_month_balance(DATE) FROM PUBLIC;

GRANT EXECUTE ON FUNCTION public.check_transaction_created_at() TO wallet_role, wallet_owner;
GRANT EXECUTE ON FUNCTION public.check_transaction_balanced() TO wallet_role, wallet_owner;
GRANT EXECUTE ON FUNCTION public.forbid_ledger_changes() TO wallet_role, wallet_owner;
GRANT EXECUTE ON FUNCTION public.fold_account_month_balance(DATE) TO wallet_owner;