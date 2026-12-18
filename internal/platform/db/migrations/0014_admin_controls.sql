-- 0014_admin_controls.sql
-- Dashboard users, the audit log of admin actions and the emergency stop.

-- A dashboard user signs in with a token Mobtale shows once; only its hash is
-- kept. A super admin runs Mobtale; a brand user is tied to one brand and a
-- publisher user to one publisher, for the reporting views.
CREATE TABLE dashboard_users (
    id           TEXT        PRIMARY KEY,
    name         TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 100),
    role         TEXT        NOT NULL CHECK (role IN ('super_admin', 'brand', 'publisher')),
    brand_id     TEXT        CONSTRAINT dashboard_users_brand_fkey REFERENCES brands (id),
    publisher_id TEXT        CONSTRAINT dashboard_users_publisher_fkey REFERENCES publishers (id),
    token_hash   TEXT        NOT NULL UNIQUE,
    token_prefix TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL,
    disabled_at  TIMESTAMPTZ,
    CHECK (
        (role = 'super_admin' AND brand_id IS NULL AND publisher_id IS NULL)
        OR (role = 'brand' AND brand_id IS NOT NULL AND publisher_id IS NULL)
        OR (role = 'publisher' AND publisher_id IS NOT NULL AND brand_id IS NULL)
    )
);

-- One row per admin change, written before the change runs so nothing runs
-- unrecorded. status stays empty if the change never finished. target holds
-- the route's path values, never the request body.
CREATE TABLE admin_audit_log (
    id          BIGSERIAL   PRIMARY KEY,
    actor_id    TEXT        NOT NULL,
    method      TEXT        NOT NULL,
    route       TEXT        NOT NULL,
    target      JSONB       NOT NULL DEFAULT '{}',
    request_id  TEXT        NOT NULL,
    status      INTEGER,
    created_at  TIMESTAMPTZ NOT NULL,
    finished_at TIMESTAMPTZ,
    CHECK ((status IS NULL) = (finished_at IS NULL))
);

CREATE INDEX admin_audit_log_actor_idx ON admin_audit_log (actor_id, id);

-- While a stop is active, ad requests offer no gigs. At most one is active.
CREATE TABLE emergency_stops (
    id         TEXT        PRIMARY KEY,
    reason     TEXT        NOT NULL CHECK (char_length(reason) BETWEEN 1 AND 500),
    started_by TEXT        NOT NULL,
    started_at TIMESTAMPTZ NOT NULL,
    cleared_by TEXT,
    cleared_at TIMESTAMPTZ,
    CHECK ((cleared_by IS NULL) = (cleared_at IS NULL)),
    CHECK (cleared_at IS NULL OR cleared_at >= started_at)
);

CREATE UNIQUE INDEX emergency_stops_one_active_idx ON emergency_stops ((true)) WHERE cleared_at IS NULL;
CREATE INDEX emergency_stops_started_idx ON emergency_stops (started_at DESC, id DESC);

ALTER TABLE ad_decisions DROP CONSTRAINT ad_decisions_empty_reason_check;
ALTER TABLE ad_decisions ADD CONSTRAINT ad_decisions_empty_reason_check
    CHECK (empty_reason IN ('NO_GIGS', 'DAILY_CAP_REACHED', 'PAUSED'));
