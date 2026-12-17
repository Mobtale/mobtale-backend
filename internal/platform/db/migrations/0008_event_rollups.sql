-- 0008_event_rollups.sql
-- Daily summaries of SDK events for reporting, rebuilt by the worker from
-- sdk_events. A day is counted by when the server received each event, in
-- the business time zone, because the SDK's clock is not trusted. Summaries
-- outlive the raw events, which the retention cleanup deletes.

CREATE TABLE sdk_event_daily_rollups (
    day          DATE        NOT NULL,
    publisher_id TEXT        NOT NULL REFERENCES publishers (id),
    app_id       TEXT        NOT NULL REFERENCES apps (id),
    environment  TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    -- NULL for events not linked to a delivery, such as sdk_initialized.
    campaign_id  TEXT        REFERENCES campaigns (id),
    name         TEXT        NOT NULL,
    events       BIGINT      NOT NULL CHECK (events > 0),
    -- Distinct within the row's day only, so they cannot be summed across days.
    users        BIGINT      NOT NULL CHECK (users > 0),
    sessions     BIGINT      NOT NULL CHECK (sessions > 0),
    rolled_up_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX sdk_event_daily_rollups_key_idx
    ON sdk_event_daily_rollups (day, publisher_id, app_id, environment, coalesce(campaign_id, ''), name);
