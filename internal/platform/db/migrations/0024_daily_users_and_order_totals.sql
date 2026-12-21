-- One row per partner user, app, environment and business day on which the
-- user started an SDK session there, for a publisher's daily active users.
-- Kept as long as SDK events (MOBTALE_EVENT_RETENTION).
CREATE TABLE sdk_daily_users (
    day             DATE NOT NULL,
    app_id          TEXT NOT NULL REFERENCES apps (id),
    environment     TEXT NOT NULL CHECK (environment IN ('sandbox', 'live')),
    partner_user_id TEXT NOT NULL REFERENCES partner_users (id),
    publisher_id    TEXT NOT NULL REFERENCES publishers (id),
    PRIMARY KEY (app_id, environment, day, partner_user_id)
);

CREATE INDEX sdk_daily_users_publisher_day ON sdk_daily_users (publisher_id, day);

-- The order total a partner may send when it confirms a redemption, in
-- paise. Empty when the partner did not send one.
ALTER TABLE redemptions ADD COLUMN order_total_paise BIGINT CHECK (order_total_paise > 0);

CREATE INDEX redemptions_confirmed_publisher_idx ON redemptions (publisher_id, decided_at) WHERE status = 'confirmed';
