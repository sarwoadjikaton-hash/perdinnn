CREATE TABLE telegram_accounts (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    chat_id BIGINT NOT NULL UNIQUE,
    telegram_username VARCHAR(255),
    linked_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_telegram_accounts_chat_id ON telegram_accounts(chat_id);

CREATE TABLE telegram_activation_codes (
    code_hash CHAR(64) PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX idx_telegram_activation_codes_user ON telegram_activation_codes(user_id);
CREATE INDEX idx_telegram_activation_codes_expiry ON telegram_activation_codes(expires_at) WHERE used_at IS NULL;

CREATE TABLE telegram_report_sessions (
    chat_id BIGINT PRIMARY KEY REFERENCES telegram_accounts(chat_id) ON DELETE CASCADE,
    travel_record_id UUID NOT NULL REFERENCES travel_records(id) ON DELETE CASCADE,
    state VARCHAR(32) NOT NULL CHECK (state IN ('awaiting_text','awaiting_photos')),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE telegram_reminder_log (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    travel_record_id UUID NOT NULL REFERENCES travel_records(id) ON DELETE CASCADE,
    reminder_date DATE NOT NULL,
    sent_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (travel_record_id, reminder_date)
);
