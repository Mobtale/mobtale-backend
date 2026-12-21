-- 0017_publisher_portal_indexes.sql
-- A publisher's integration status reads its own SDK events by time, and the
-- campaign performance report now counts rejected completions by day.

CREATE INDEX sdk_events_publisher_received_idx ON sdk_events (publisher_id, received_at);
CREATE INDEX engagements_rejected_completed_idx ON engagements (completed_at) WHERE status = 'rejected';
