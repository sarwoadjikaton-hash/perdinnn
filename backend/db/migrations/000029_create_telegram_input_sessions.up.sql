CREATE TABLE IF NOT EXISTS telegram_input_sessions (
    chat_id BIGINT PRIMARY KEY REFERENCES telegram_accounts(chat_id) ON DELETE CASCADE,
    step VARCHAR(50) NOT NULL,
    draft_data JSONB NOT NULL DEFAULT '{}'::jsonb,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_telegram_input_sessions_chat_id ON telegram_input_sessions(chat_id);
