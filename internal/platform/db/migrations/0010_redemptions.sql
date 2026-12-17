-- A redemption reserves a user's credits against one partner order, then
-- spends them (confirmed) or lets them go (cancelled, or expired at
-- expires_at). Reserved credits move in the ledger only when confirmed; until
-- then they are held by the row itself.
CREATE TABLE redemptions (
    id              TEXT        PRIMARY KEY,
    publisher_id    TEXT        NOT NULL REFERENCES publishers (id),
    environment     TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    partner_user_id TEXT        NOT NULL REFERENCES partner_users (id),
    order_ref       TEXT        NOT NULL CHECK (char_length(order_ref) BETWEEN 1 AND 128),
    amount_credits  BIGINT      NOT NULL CHECK (amount_credits > 0),
    amount_paise    BIGINT      NOT NULL CHECK (amount_paise > 0),
    status          TEXT        NOT NULL DEFAULT 'reserved'
                                CHECK (status IN ('reserved', 'confirmed', 'cancelled', 'expired')),
    created_at      TIMESTAMPTZ NOT NULL,
    expires_at      TIMESTAMPTZ NOT NULL,
    decided_at      TIMESTAMPTZ,
    UNIQUE (publisher_id, environment, order_ref),
    CHECK ((status = 'reserved') = (decided_at IS NULL)),
    CHECK (expires_at > created_at)
);

CREATE INDEX redemptions_reserved_user_idx ON redemptions (partner_user_id) WHERE status = 'reserved';
CREATE INDEX redemptions_reserved_expiry_idx ON redemptions (expires_at) WHERE status = 'reserved';
