-- 0005_decisioning.sql
-- The decision log: every ad request, what it was offered, and the
-- deliveries a completion must later point back to. Price and reward are
-- copied onto each delivery so the user is paid what they were shown even if
-- the campaign changes. No personal data: users appear only by internal id.
--
-- An open live delivery (not completed, not expired) holds its price against
-- the campaign's budget, so the budget is never promised twice. A user who
-- asks again while a delivery is open is shown the same delivery.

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
-- Ad requests per user, for the rate limit.
CREATE INDEX ad_decisions_partner_user_created_idx ON ad_decisions (partner_user_id, created_at);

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
    -- Set by verification when the user completes the gig. Completions count
    -- toward the user's daily caps.
    completed_at    TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (decision_id, rank)
);

-- Served counts per campaign.
CREATE INDEX deliveries_campaign_created_idx ON deliveries (campaign_id, created_at);
-- Budget held by open live deliveries.
CREATE INDEX deliveries_open_live_idx ON deliveries (campaign_id, expires_at)
    WHERE completed_at IS NULL AND environment = 'live';
-- A user's open deliveries on a placement, to show the same one again.
CREATE INDEX deliveries_open_partner_user_idx ON deliveries (partner_user_id, placement_id, expires_at)
    WHERE completed_at IS NULL;
-- A user's completions per day, for the daily caps.
CREATE INDEX deliveries_completed_partner_user_idx ON deliveries (partner_user_id, completed_at)
    WHERE completed_at IS NOT NULL;

-- What each decision offered, in order. A delivery shown again appears under
-- every decision that showed it.
CREATE TABLE ad_decision_gigs (
    decision_id TEXT     NOT NULL REFERENCES ad_decisions (id) ON DELETE CASCADE,
    rank        SMALLINT NOT NULL CHECK (rank >= 1),
    delivery_id TEXT     NOT NULL REFERENCES deliveries (id),
    PRIMARY KEY (decision_id, rank)
);
