DROP TRIGGER IF EXISTS transactions_created_at_check ON public.transactions;
CREATE TRIGGER transactions_created_at_check
    BEFORE INSERT
    ON public.transactions
    FOR EACH ROW
EXECUTE FUNCTION public.check_transaction_created_at();

DROP TRIGGER IF EXISTS transactions_balanced ON transactions;
CREATE CONSTRAINT TRIGGER transactions_balanced
    AFTER INSERT
    ON public.transactions
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW
EXECUTE FUNCTION public.check_transaction_balanced('transactions');

DROP TRIGGER IF EXISTS entries_balanced ON entries;
CREATE CONSTRAINT TRIGGER entries_balanced
    AFTER INSERT
    ON public.entries
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW
EXECUTE FUNCTION public.check_transaction_balanced('entries');

DROP TRIGGER IF EXISTS transactions_append_only ON transactions;
CREATE TRIGGER transactions_append_only
    BEFORE UPDATE OR DELETE
    ON public.transactions
    FOR EACH ROW
EXECUTE FUNCTION public.forbid_ledger_changes();

DROP TRIGGER IF EXISTS transactions_append_only_truncate ON public.transactions;
CREATE TRIGGER transactions_append_only_truncate
    BEFORE TRUNCATE
    ON public.transactions
    FOR EACH STATEMENT
EXECUTE FUNCTION public.forbid_ledger_changes();

DROP TRIGGER IF EXISTS entries_append_only ON entries;
CREATE TRIGGER entries_append_only
    BEFORE UPDATE OR DELETE
    ON public.entries
    FOR EACH ROW
EXECUTE FUNCTION public.forbid_ledger_changes();

DROP TRIGGER IF EXISTS entries_append_only_truncate ON public.entries;
CREATE TRIGGER entries_append_only_truncate
    BEFORE TRUNCATE
    ON public.entries
    FOR EACH STATEMENT
EXECUTE FUNCTION public.forbid_ledger_changes();