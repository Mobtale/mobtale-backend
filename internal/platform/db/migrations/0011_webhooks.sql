-- Where a publisher's backend hears about its users' credits, one URL per
-- environment. Setting a new URL retires the old one. The signing secret is
-- never stored: it is derived from MOBTALE_WEBHOOK_SIGNING_KEY and the id.
CREATE TABLE webhook_endpoints (
    id           TEXT        PRIMARY KEY,
    publisher_id TEXT        NOT NULL REFERENCES publishers (id),
    environment  TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    url          TEXT        NOT NULL CHECK (char_length(url) BETWEEN 1 AND 2048),
    created_at   TIMESTAMPTZ NOT NULL,
    retired_at   TIMESTAMPTZ,
    CHECK (retired_at IS NULL OR retired_at >= created_at)
);

CREATE UNIQUE INDEX webhook_endpoints_active_idx
    ON webhook_endpoints (publisher_id, environment) WHERE retired_at IS NULL;

-- The outbox. A row is written in the same transaction as the change it
-- reports, so a committed change is always reported and a rolled-back one
-- never is. body is the exact JSON that is signed and sent. dedupe_key makes
-- writing the same event twice a no-op.
CREATE TABLE webhook_events (
    id               TEXT        PRIMARY KEY,
    publisher_id     TEXT        NOT NULL REFERENCES publishers (id),
    environment      TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    type             TEXT        NOT NULL,
    dedupe_key       TEXT        NOT NULL UNIQUE,
    body             JSONB       NOT NULL,
    status           TEXT        NOT NULL DEFAULT 'pending'
                                 CHECK (status IN ('pending', 'delivered', 'failed', 'skipped')),
    attempts         INT         NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    created_at       TIMESTAMPTZ NOT NULL,
    next_attempt_at  TIMESTAMPTZ NOT NULL,
    last_status_code INT,
    last_error       TEXT,
    finished_at      TIMESTAMPTZ,
    CHECK ((status = 'pending') = (finished_at IS NULL))
);

CREATE INDEX webhook_events_due_idx ON webhook_events (next_attempt_at) WHERE status = 'pending';
CREATE INDEX webhook_events_publisher_idx ON webhook_events (publisher_id, created_at);
