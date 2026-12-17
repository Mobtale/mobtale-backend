-- 0004_campaigns.sql
-- Campaigns a brand runs: what one verified engagement costs, what the user
-- earns, when it may serve, where, and the Video Poll it shows. Money is not
-- here: the budget lives in the ledger account budget_account_id points to.

CREATE TABLE campaigns (
    id                TEXT        PRIMARY KEY,
    brand_id          TEXT        NOT NULL REFERENCES brands (id),
    name              TEXT        NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    gig_type          TEXT        NOT NULL CHECK (gig_type IN ('video_poll')),
    status            TEXT        NOT NULL DEFAULT 'draft'
                                  CHECK (status IN ('draft', 'active', 'paused', 'ended')),
    price_paise       BIGINT      NOT NULL CHECK (price_paise > 0),
    reward_credits    BIGINT      NOT NULL CHECK (reward_credits > 0),
    budget_account_id BIGINT      NOT NULL UNIQUE REFERENCES ledger_accounts (id),
    starts_at         TIMESTAMPTZ NOT NULL,
    ends_at           TIMESTAMPTZ CHECK (ends_at > starts_at),
    creative          JSONB       NOT NULL,
    poll              JSONB       NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    approved_at       TIMESTAMPTZ,
    ended_at          TIMESTAMPTZ
);

CREATE INDEX campaigns_brand_idx ON campaigns (brand_id);
-- Decisioning reads active campaigns only.
CREATE INDEX campaigns_active_idx ON campaigns (status) WHERE status = 'active';

CREATE TABLE campaign_placements (
    campaign_id  TEXT NOT NULL REFERENCES campaigns (id),
    placement_id TEXT NOT NULL REFERENCES placements (id),
    PRIMARY KEY (campaign_id, placement_id)
);

-- Decisioning looks campaigns up by placement.
CREATE INDEX campaign_placements_placement_idx ON campaign_placements (placement_id);
