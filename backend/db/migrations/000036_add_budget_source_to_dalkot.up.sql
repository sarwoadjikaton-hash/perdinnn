-- Hubungkan Perjalanan Dinas Dalam Kota (Dalkot) ke Sumber Dana (GUP/LS) dan status pembayaran.

ALTER TABLE dalkot_records
    ADD COLUMN IF NOT EXISTS budget_source VARCHAR(10),
    ADD COLUMN IF NOT EXISTS finance_source_id UUID,
    ADD COLUMN IF NOT EXISTS payment_status VARCHAR(20) NOT NULL DEFAULT 'Unpaid';

ALTER TABLE dalkot_records
    DROP CONSTRAINT IF EXISTS chk_dalkot_records_budget_source;

ALTER TABLE dalkot_records
    ADD CONSTRAINT chk_dalkot_records_budget_source
    CHECK (budget_source IS NULL OR budget_source IN ('GUP', 'LS'));

ALTER TABLE dalkot_records
    DROP CONSTRAINT IF EXISTS chk_dalkot_records_payment_status;

ALTER TABLE dalkot_records
    ADD CONSTRAINT chk_dalkot_records_payment_status
    CHECK (payment_status IN ('Unpaid', 'Paid'));

ALTER TABLE dalkot_records
    DROP CONSTRAINT IF EXISTS fk_dalkot_records_finance_source;

ALTER TABLE dalkot_records
    ADD CONSTRAINT fk_dalkot_records_finance_source
    FOREIGN KEY (finance_source_id)
    REFERENCES finance_sources(id)
    ON DELETE RESTRICT;

CREATE INDEX IF NOT EXISTS idx_dalkot_records_finance_source
    ON dalkot_records(finance_source_id);
