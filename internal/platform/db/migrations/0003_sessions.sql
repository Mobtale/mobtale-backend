-- 0003_sessions.sql
-- Partner users and the short-lived SDK sessions a partner backend creates
-- for them. A user is an opaque partner_user_ref, scoped to one publisher and
-- one environment, so profiles are never joined across partners and sandbox
-- users never mix with live ones.

CREATE TABLE partner_users (
    id               TEXT        PRIMARY KEY,
    publisher_id     TEXT        NOT NULL REFERENCES publishers (id),
    environment      TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    partner_user_ref TEXT        NOT NULL CHECK (char_length(partner_user_ref) BETWEEN 1 AND 128),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (publisher_id, environment, partner_user_ref)
);

-- Only a SHA-256 hash of each session token is stored, like API secrets.
CREATE TABLE sdk_sessions (
    id              TEXT        PRIMARY KEY,
    token_hash      TEXT        NOT NULL UNIQUE,
    partner_user_id TEXT        NOT NULL REFERENCES partner_users (id),
    publisher_id    TEXT        NOT NULL REFERENCES publishers (id),
    app_id          TEXT        NOT NULL REFERENCES apps (id),
    credential_id   TEXT        NOT NULL REFERENCES api_credentials (id),
    environment     TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at      TIMESTAMPTZ NOT NULL,
    CHECK (expires_at > created_at)
);

-- These serve the per-app and per-user rate limits and the cleanup job.
CREATE INDEX sdk_sessions_app_created_idx ON sdk_sessions (app_id, created_at);
CREATE INDEX sdk_sessions_partner_user_created_idx ON sdk_sessions (partner_user_id, created_at);
CREATE INDEX sdk_sessions_expires_idx ON sdk_sessions (expires_at);
