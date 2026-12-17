-- 0002_tenancy.sql
-- Who is on the platform: advertiser brands, publishers, their apps and
-- placements, and the API credentials partner backends authenticate with.
-- Ids are text with a type prefix (brd_, pub_, app_, plc_, key_) so they can
-- be used directly as ledger owner refs.

CREATE TABLE brands (
    id         TEXT        PRIMARY KEY,
    name       TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE publishers (
    id         TEXT        PRIMARY KEY,
    name       TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE apps (
    id           TEXT        PRIMARY KEY,
    publisher_id TEXT        NOT NULL REFERENCES publishers (id),
    name         TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    platform     TEXT        NOT NULL CHECK (platform IN ('android', 'ios', 'web')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX apps_publisher_idx ON apps (publisher_id);

CREATE TABLE placements (
    id         TEXT        PRIMARY KEY,
    app_id     TEXT        NOT NULL REFERENCES apps (id),
    name       TEXT        NOT NULL CHECK (length(name) BETWEEN 1 AND 120),
    gig_types  TEXT[]      NOT NULL CHECK (cardinality(gig_types) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX placements_app_idx ON placements (app_id);

-- Only a SHA-256 hash of each secret is stored. Secrets are 256-bit random
-- values, so a fast hash is enough and lookups can use the unique index.
CREATE TABLE api_credentials (
    id            TEXT        PRIMARY KEY,
    app_id        TEXT        NOT NULL REFERENCES apps (id),
    environment   TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    secret_hash   TEXT        NOT NULL UNIQUE,
    secret_prefix TEXT        NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    revoked_at    TIMESTAMPTZ
);

CREATE INDEX api_credentials_app_idx ON api_credentials (app_id);
