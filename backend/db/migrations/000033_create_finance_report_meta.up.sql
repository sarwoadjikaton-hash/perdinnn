CREATE TABLE IF NOT EXISTS travel_finance_report_meta (
    travel_record_id UUID PRIMARY KEY REFERENCES travel_records(id) ON DELETE CASCADE,
    spm_number VARCHAR(100) NOT NULL DEFAULT '',
    spm_date DATE NULL,
    drpp_number VARCHAR(100) NOT NULL DEFAULT '',
    origin_city VARCHAR(120) NOT NULL DEFAULT 'Jakarta',
    transport_carrier VARCHAR(255) NOT NULL DEFAULT '',
    hotel_name VARCHAR(255) NOT NULL DEFAULT '',
    ticket_go_number VARCHAR(120) NOT NULL DEFAULT '',
    ticket_back_number VARCHAR(120) NOT NULL DEFAULT '',
    hotel_30_nights INT NOT NULL DEFAULT 0,
    hotel_30_base_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
    representation_rate DOUBLE PRECISION NOT NULL DEFAULT 0,
    representation_days INT NOT NULL DEFAULT 0,
    received_amount DOUBLE PRECISION NOT NULL DEFAULT 0,
    refund_date DATE NULL,
    refund_amount DOUBLE PRECISION NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
