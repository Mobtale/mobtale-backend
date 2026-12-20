-- 0016_unrefunded_ended_campaigns.sql
-- Ending a campaign keeps back the budget held for gigs in progress, and the
-- worker refunds it once they finish or expire. The worker finds those
-- campaigns by this index.

CREATE INDEX campaigns_unrefunded_ended_idx ON campaigns (ended_at) WHERE status = 'ended' AND refunded_at IS NULL;
