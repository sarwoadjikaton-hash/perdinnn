ALTER TABLE dalkot_records
    ADD COLUMN IF NOT EXISTS pimpinan_report_content TEXT NOT NULL DEFAULT '';
