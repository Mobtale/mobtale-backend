-- 0009_engagements.sql
-- Engagements: a user starting a delivered gig and, once the server has
-- verified it, completing it. One delivery has at most one engagement, and
-- one engagement pays at most once. No personal data: the device id is kept
-- only as a SHA-256 hash, to check a completion comes from the same device.

CREATE TABLE engagements (
    id                     TEXT        PRIMARY KEY,
    delivery_id            TEXT        NOT NULL UNIQUE REFERENCES deliveries (id),
    campaign_id            TEXT        NOT NULL REFERENCES campaigns (id),
    partner_user_id        TEXT        NOT NULL REFERENCES partner_users (id),
    publisher_id           TEXT        NOT NULL REFERENCES publishers (id),
    app_id                 TEXT        NOT NULL REFERENCES apps (id),
    environment            TEXT        NOT NULL CHECK (environment IN ('sandbox', 'live')),
    device_id_hash         TEXT        NOT NULL,
    -- The delivery's terms, so the engagement pays what the user was shown.
    price_paise            BIGINT      NOT NULL CHECK (price_paise > 0),
    reward_credits         BIGINT      NOT NULL CHECK (reward_credits >= 0),
    status                 TEXT        NOT NULL DEFAULT 'started' CHECK (status IN ('started', 'verified', 'rejected')),
    -- Server time; the duration check uses it, never the SDK's clock.
    started_at             TIMESTAMPTZ NOT NULL,
    start_token_expires_at TIMESTAMPTZ NOT NULL CHECK (start_token_expires_at > started_at),
    -- Set once the completion is decided, verified or rejected.
    completed_at           TIMESTAMPTZ,
    completion_key         TEXT        CHECK (char_length(completion_key) BETWEEN 1 AND 128),
    answer_option_id       TEXT,
    -- Why a completion was rejected. Never sent to the SDK.
    rejection_reason       TEXT,
    credits_earned         BIGINT      CHECK (credits_earned >= 0),
    -- The spendable balance right after the payment, so a retried completion
    -- gets back exactly what the first one did.
    balance_credits_after  BIGINT,
    created_at             TIMESTAMPTZ NOT NULL DEFAULT now(),
    CHECK ((status = 'started') = (completed_at IS NULL)),
    CHECK ((status = 'rejected') = (rejection_reason IS NOT NULL)),
    CHECK ((status = 'verified') = (credits_earned IS NOT NULL AND balance_credits_after IS NOT NULL))
);

-- A user's engagements, newest first.
CREATE INDEX engagements_partner_user_started_idx ON engagements (partner_user_id, started_at);
-- Verified engagements per campaign, for reporting and reconciliation.
CREATE INDEX engagements_campaign_completed_idx ON engagements (campaign_id, completed_at) WHERE status = 'verified';

-- A started engagement keeps its delivery's price held against the campaign
-- budget until its start token expires, so a completion that comes after the
-- delivery itself expired can still be paid.
ALTER TABLE deliveries ADD COLUMN held_until TIMESTAMPTZ;

-- Events whose engagementId names one of the sending user's engagements are
-- linked to it; any other engagementId is kept as sent only.
ALTER TABLE sdk_events ADD COLUMN engagement_id TEXT REFERENCES engagements (id);
CREATE INDEX sdk_events_engagement_idx ON sdk_events (engagement_id) WHERE engagement_id IS NOT NULL;
