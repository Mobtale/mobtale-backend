package repository

// campaignSelect is the shared start of every query that reads whole
// campaigns; callers add WHERE, GROUP BY c.id and any ORDER BY.
const campaignSelect = `
	SELECT c.id, c.brand_id, c.name, c.gig_type, c.status, c.price_paise, c.reward_credits,
	       c.daily_budget_paise, c.budget_account_id, c.starts_at, c.ends_at, c.creative, c.poll,
	       c.created_at, c.updated_at, c.ended_at, c.refunded_at,
	       COALESCE(array_agg(cp.placement_id ORDER BY cp.placement_id)
	                FILTER (WHERE cp.placement_id IS NOT NULL), '{}')
	FROM campaigns c
	LEFT JOIN campaign_placements cp ON cp.campaign_id = c.id`
