ALTER TABLE dalkot_records
    ADD COLUMN IF NOT EXISTS assignment_letters JSONB NOT NULL DEFAULT '[]'::jsonb;
