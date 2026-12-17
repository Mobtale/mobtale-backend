-- 0005_decisioning.sql
-- The decision log: every ad request, what it was offered, and the
-- deliveries a completion must later point back to. Price and reward are
-- copied onto each delivery so the user is paid what they were shown even if
-- the campaign changes. No personal data: users appear only by internal id.

CREATE TABLE ad_decisions (
    id              TEXT        PRIMARY KEY,
    session_id      TEXT        NOT NULL,
    partner_user_id TEXT        NOT NULL REFERENCES partner_users (id),
    publisher_id    TEXT        NOT NULL REFERENCES publishers (id),
    app_id          TEXT        NOT NULL REFERENCES apps (id),
    placement_id    TEXT        NOT NULL REFERENCES placements (id),
    environment     TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    max_gigs        SMALLINT    NOT NULL CHECK (max_gigs BETWEEN 1 AND 3),
    -- How many campaigns could serve before ranking cut the list to max_gigs.
    candidate_count INTEGER     NOT NULL CHECK (candidate_count >= 0),
    empty_reason    TEXT        CHECK (empty_reason IN ('NO_GIGS', 'DAILY_CAP_REACHED')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Fill rate per placement per day.
CREATE INDEX ad_decisions_placement_created_idx ON ad_decisions (placement_id, created_at);

CREATE TABLE deliveries (
    id              TEXT        PRIMARY KEY,
    decision_id     TEXT        NOT NULL REFERENCES ad_decisions (id),
    campaign_id     TEXT        NOT NULL REFERENCES campaigns (id),
    partner_user_id TEXT        NOT NULL REFERENCES partner_users (id),
    publisher_id    TEXT        NOT NULL REFERENCES publishers (id),
    app_id          TEXT        NOT NULL REFERENCES apps (id),
    placement_id    TEXT        NOT NULL REFERENCES placements (id),
    environment     TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    rank            SMALLINT    NOT NULL CHECK (rank >= 1),
    price_paise     BIGINT      NOT NULL CHECK (price_paise > 0),
    reward_credits  BIGINT      NOT NULL CHECK (reward_credits > 0),
    expires_at      TIMESTAMPTZ NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (decision_id, rank)
);

-- Served counts per campaign, and frequency caps per user once events land.
CREATE INDEX deliveries_campaign_created_idx ON deliveries (campaign_id, created_at);
CREATE INDEX deliveries_partner_user_created_idx ON deliveries (partner_user_id, created_at);
