-- 0015_report_indexes.sql
-- The campaign performance report counts deliveries, starts and verifications
-- by day across every campaign, so it reads these tables by time alone.

CREATE INDEX deliveries_created_idx ON deliveries (created_at);
CREATE INDEX engagements_started_idx ON engagements (started_at);
CREATE INDEX engagements_verified_completed_idx ON engagements (completed_at) WHERE status = 'verified';
