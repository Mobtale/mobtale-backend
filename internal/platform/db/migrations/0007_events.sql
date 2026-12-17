-- 0007_events.sql
-- Analytics events the SDK sends in batches. They are never trusted for
-- credits or billing: verification decides those on the server.
--
-- session_id has no foreign key on purpose: expired sessions are deleted by
-- the cleanup job, and their events stay. A retried batch is deduplicated on
-- (session_id, sequence).

CREATE TABLE sdk_events (
    id                TEXT        PRIMARY KEY,
    session_id        TEXT        NOT NULL,
    sequence          BIGINT      NOT NULL CHECK (sequence >= 0),
    sdk_event_id      TEXT        NOT NULL CHECK (char_length(sdk_event_id) BETWEEN 1 AND 64),
    partner_user_id   TEXT        NOT NULL REFERENCES partner_users (id),
    publisher_id      TEXT        NOT NULL REFERENCES publishers (id),
    app_id            TEXT        NOT NULL REFERENCES apps (id),
    environment       TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    name              TEXT        NOT NULL,
    occurred_at       TIMESTAMPTZ NOT NULL,
    received_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    -- Set only when the SDK's deliveryId is one this server signed for this
    -- user; a bad or foreign deliveryId keeps the event without the link.
    delivery_id       TEXT        REFERENCES deliveries (id),
    -- As the SDK sent it. Verification checks engagements; this does not.
    sdk_engagement_id TEXT        CHECK (char_length(sdk_engagement_id) BETWEEN 1 AND 64),
    properties        JSONB       NOT NULL DEFAULT '{}'::jsonb,
    sdk_version       TEXT        NOT NULL,
    platform          TEXT        NOT NULL,
    UNIQUE (session_id, sequence)
);

-- These serve the per-session rate limit, reporting by delivery and the
-- retention cleanup.
CREATE INDEX sdk_events_session_received_idx ON sdk_events (session_id, received_at);
CREATE INDEX sdk_events_delivery_idx ON sdk_events (delivery_id) WHERE delivery_id IS NOT NULL;
CREATE INDEX sdk_events_received_idx ON sdk_events (received_at);
