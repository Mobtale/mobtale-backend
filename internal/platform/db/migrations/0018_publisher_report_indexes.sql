-- 0018_publisher_report_indexes.sql
-- The publisher dashboard reads one publisher's ad requests, engagements and
-- redemptions by time.

CREATE INDEX ad_decisions_publisher_created_idx ON ad_decisions (publisher_id, created_at);
CREATE INDEX engagements_publisher_started_idx ON engagements (publisher_id, started_at, id);
CREATE INDEX redemptions_publisher_created_idx ON redemptions (publisher_id, created_at, id);
