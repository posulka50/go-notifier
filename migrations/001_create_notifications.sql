CREATE TABLE IF NOT EXISTS notifications (
    id          UUID         PRIMARY KEY,
    type        VARCHAR(20)  NOT NULL,
    recipient   TEXT         NOT NULL,
    subject     TEXT         NOT NULL DEFAULT '',
    body        TEXT         NOT NULL DEFAULT '',
    webhook_url TEXT         NOT NULL DEFAULT '',
    metadata    TEXT         NOT NULL DEFAULT '{}',
    status      VARCHAR(20)  NOT NULL DEFAULT 'pending',
    attempts    INT          NOT NULL DEFAULT 0,
    error       TEXT         NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_notifications_status     ON notifications (status);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications (created_at DESC);
