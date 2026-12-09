DROP INDEX IF EXISTS idx_dalkot_records_finance_source;

ALTER TABLE dalkot_records
    DROP CONSTRAINT IF EXISTS fk_dalkot_records_finance_source,
    DROP CONSTRAINT IF EXISTS chk_dalkot_records_payment_status,
    DROP CONSTRAINT IF EXISTS chk_dalkot_records_budget_source;

ALTER TABLE dalkot_records
    DROP COLUMN IF EXISTS payment_status,
    DROP COLUMN IF EXISTS finance_source_id,
    DROP COLUMN IF EXISTS budget_source;
