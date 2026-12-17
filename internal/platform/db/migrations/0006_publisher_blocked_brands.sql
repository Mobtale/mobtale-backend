-- 0006_publisher_blocked_brands.sql
-- Brands a publisher does not want shown in its apps. Decisioning leaves
-- their campaigns out, and partner config will list them for the SDK.

CREATE TABLE publisher_blocked_brands (
    publisher_id TEXT        NOT NULL REFERENCES publishers (id),
    brand_id     TEXT        NOT NULL REFERENCES brands (id),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (publisher_id, brand_id)
);
