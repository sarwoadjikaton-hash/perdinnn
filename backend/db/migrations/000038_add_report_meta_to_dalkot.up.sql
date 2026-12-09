ALTER TABLE dalkot_records
ADD COLUMN IF NOT EXISTS report_meta JSONB NOT NULL DEFAULT '{}'::jsonb;
