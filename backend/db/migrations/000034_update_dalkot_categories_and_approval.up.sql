-- Perbarui kategori Dalkot (Uang Harian, Transport, Uang Harian + Transport)
-- dan tambahkan alur verifikasi persetujuan (Pending, Sukses, Ditolak).

ALTER TABLE dalkot_records
    ADD COLUMN IF NOT EXISTS rejection_reason TEXT,
    ADD COLUMN IF NOT EXISTS verified_by UUID,
    ADD COLUMN IF NOT EXISTS verified_at TIMESTAMPTZ;

ALTER TABLE dalkot_records
    DROP CONSTRAINT IF EXISTS dalkot_records_category_check;

ALTER TABLE dalkot_records
    ADD CONSTRAINT dalkot_records_category_check
    CHECK (category IN (
        'Uang Harian',
        'Transport',
        'Uang Harian + Transport',
        'Jam Kerja',
        'Overtime',
        'Hari Libur'
    ));

ALTER TABLE dalkot_records
    DROP CONSTRAINT IF EXISTS dalkot_records_policy_category_check;

ALTER TABLE dalkot_records
    ADD CONSTRAINT dalkot_records_policy_category_check
    CHECK (
        policy_category IS NULL OR
        policy_category IN (
            'UANG_HARIAN',
            'TRANSPORT',
            'UANG_HARIAN_TRANSPORT',
            'JAM_KERJA',
            'OVERTIME',
            'HARI_LIBUR'
        )
    );

ALTER TABLE dalkot_records
    DROP CONSTRAINT IF EXISTS dalkot_records_status_check;

ALTER TABLE dalkot_records
    ADD CONSTRAINT dalkot_records_status_check
    CHECK (status IN ('Draft', 'Pending', 'Sukses', 'Ditolak'));

ALTER TABLE dalkot_record_officers
    DROP CONSTRAINT IF EXISTS dalkot_record_officers_status_check;

ALTER TABLE dalkot_record_officers
    ADD CONSTRAINT dalkot_record_officers_status_check
    CHECK (status IN ('Draft', 'Pending', 'Sukses', 'Ditolak'));
