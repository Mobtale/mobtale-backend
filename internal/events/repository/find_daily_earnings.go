package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// The publisher's share is read from the ledger, never worked out here: the
// entry on its payable account ($7) in the engagement's payment transaction
// ($8 plus the engagement id). Sandbox engagements pay no share and read as 0.
const findDailyEarningsSQL = `
	WITH payable AS (
		SELECT id FROM ledger_accounts WHERE type = $7 AND owner_ref = $4
	)
	SELECT (e.completed_at AT TIME ZONE $3)::date AS day, e.app_id, coalesce(a.name, ''),
	       d.placement_id, coalesce(p.name, ''), e.environment, e.campaign_id, coalesce(c.name, ''), coalesce(b.name, ''),
	       count(*) FILTER (WHERE e.reversed_at IS NULL)::bigint,
	       count(*) FILTER (WHERE e.reversed_at IS NOT NULL)::bigint,
	       coalesce(sum(le.amount) FILTER (WHERE e.reversed_at IS NULL), 0)::bigint,
	       coalesce(sum(le.amount) FILTER (WHERE e.reversed_at IS NOT NULL), 0)::bigint
	FROM engagements e
	JOIN deliveries d ON d.id = e.delivery_id
	LEFT JOIN apps a ON a.id = e.app_id
	LEFT JOIN placements p ON p.id = d.placement_id
	LEFT JOIN campaigns c ON c.id = e.campaign_id
	LEFT JOIN brands b ON b.id = c.brand_id
	LEFT JOIN ledger_transactions t ON t.idempotency_key = $8 || e.id
	LEFT JOIN ledger_entries le ON le.transaction_id = t.id AND le.account_id IN (SELECT id FROM payable)
	WHERE e.publisher_id = $4 AND e.status = 'verified' AND e.completed_at >= $1 AND e.completed_at < $2
	  AND ($5 = '' OR e.app_id = $5) AND ($6 = '' OR e.environment = $6) AND ($9 = '' OR e.campaign_id = $9)
	GROUP BY 1, e.app_id, a.name, d.placement_id, p.name, e.environment, e.campaign_id, c.name, b.name
	ORDER BY 1, e.app_id, d.placement_id, e.environment, e.campaign_id`

func FindDailyEarnings(ctx context.Context, q Querier, f models.SummaryFilter, days models.DayRange, zone string, ledger models.EarningsLedger) ([]models.DailyEarnings, error) {
	rows, err := q.Query(ctx, findDailyEarningsSQL, days.Start, days.End, zone, f.PublisherID, f.AppID, f.Environment,
		ledger.PayableAccountType, ledger.EngagementKeyPrefix, f.CampaignID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.DailyEarnings, error) {
		var d models.DailyEarnings
		c := &d.Counts
		err := row.Scan(&d.Day, &d.AppID, &d.AppName, &d.PlacementID, &d.PlacementName, &d.Environment,
			&d.CampaignID, &d.CampaignName, &d.BrandName, &c.Verified, &c.Reversed, &c.EarnedPaise, &c.ReversedPaise)
		d.Day = time.Date(d.Day.Year(), d.Day.Month(), d.Day.Day(), 0, 0, 0, 0, time.UTC)
		return d, err
	})
}
