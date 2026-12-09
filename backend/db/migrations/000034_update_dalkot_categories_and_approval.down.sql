ALTER TABLE dalkot_records
    DROP COLUMN IF EXISTS rejection_reason,
    DROP COLUMN IF EXISTS verified_by,
    DROP COLUMN IF EXISTS verified_at;

UPDATE dalkot_records SET status = 'Draft' WHERE status = 'Ditolak';
UPDATE dalkot_record_officers SET status = 'Pending' WHERE status = 'Ditolak';

ALTER TABLE dalkot_records
    DROP CONSTRAINT IF EXISTS dalkot_records_status_check;

ALTER TABLE dalkot_records
    ADD CONSTRAINT dalkot_records_status_check
    CHECK (status IN ('Draft', 'Pending', 'Sukses'));

ALTER TABLE dalkot_record_officers
    DROP CONSTRAINT IF EXISTS dalkot_record_officers_status_check;

ALTER TABLE dalkot_record_officers
    ADD CONSTRAINT dalkot_record_officers_status_check
    CHECK (status IN ('Draft', 'Pending', 'Sukses'));
