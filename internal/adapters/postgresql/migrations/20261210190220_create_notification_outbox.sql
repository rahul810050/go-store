
-- +goose Up
CREATE TABLE notification_outbox (
    id BIGSERIAL PRIMARY KEY,
    channel VARCHAR(20) NOT NULL DEFAULT 'email'
        CHECK (channel IN ('email')),
    recipient TEXT NOT NULL,
    subject TEXT NOT NULL,
    html_body TEXT,
    text_body TEXT,
    idempotency_key TEXT NOT NULL UNIQUE,
    status VARCHAR(20) NOT NULL DEFAULT 'pending'
        CHECK (status IN ('pending', 'processing', 'sent', 'failed')),
    attempts INTEGER NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    last_error TEXT,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    processing_started_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    sent_at TIMESTAMPTZ,
    CHECK (html_body IS NOT NULL OR text_body IS NOT NULL)
);

CREATE INDEX idx_notification_outbox_pending
ON notification_outbox (next_attempt_at, created_at)
WHERE status = 'pending';

-- +goose Down
DROP INDEX IF EXISTS idx_notification_outbox_pending;
DROP TABLE IF EXISTS notification_outbox;