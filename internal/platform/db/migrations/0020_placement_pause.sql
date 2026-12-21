-- 0020_placement_pause.sql
-- A publisher can pause a placement; a paused placement gets no gigs until resumed.

ALTER TABLE placements ADD COLUMN paused_at TIMESTAMPTZ;
