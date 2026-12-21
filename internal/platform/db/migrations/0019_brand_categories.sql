-- 0019_brand_categories.sql
-- Every brand has one advertising category, and a publisher may block whole
-- categories from its apps as well as single brands.

ALTER TABLE brands ADD COLUMN category TEXT NOT NULL DEFAULT 'other'
    CHECK (category IN ('fashion_beauty', 'food_beverages', 'finance', 'education_careers', 'gaming',
                        'entertainment', 'electronics', 'ecommerce', 'health_wellness', 'travel_mobility', 'other'));

CREATE TABLE publisher_blocked_categories (
    publisher_id TEXT        NOT NULL REFERENCES publishers (id),
    category     TEXT        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (publisher_id, category)
);
