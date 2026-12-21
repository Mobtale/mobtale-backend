package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// The share comes from the ledger entry on the publisher's payable account
// ($9) in the engagement's payment transaction ($10 plus the engagement id).
// A nil after ($6) starts at the newest.
const listPublisherEngagementsSQL = `
	WITH payable AS (
		SELECT id FROM ledger_accounts WHERE type = $9 AND owner_ref = $1
	)
	SELECT e.id,
	       CASE WHEN e.status = 'verified' AND e.reversed_at IS NOT NULL THEN 'reversed' ELSE e.status END,
	       e.started_at, e.completed_at, e.reversed_at, coalesce(e.reversal_reason, ''), e.environment,
	       e.app_id, coalesce(a.name, ''), d.placement_id, coalesce(p.name, ''),
	       e.campaign_id, coalesce(c.name, ''), coalesce(b.name, ''), e.reward_credits,
	       coalesce((SELECT sum(le.amount) FROM ledger_transactions t
	                 JOIN ledger_entries le ON le.transaction_id = t.id AND le.account_id IN (SELECT id FROM payable)
	                 WHERE t.idempotency_key = $10 || e.id), 0)::bigint
	FROM engagements e
	JOIN deliveries d ON d.id = e.delivery_id
	LEFT JOIN apps a ON a.id = e.app_id
	LEFT JOIN placements p ON p.id = d.placement_id
	LEFT JOIN campaigns c ON c.id = e.campaign_id
	LEFT JOIN brands b ON b.id = c.brand_id
	WHERE e.publisher_id = $1
	  AND ($2 = ''
	       OR ($2 = 'reversed' AND e.status = 'verified' AND e.reversed_at IS NOT NULL)
	       OR ($2 = 'verified' AND e.status = 'verified' AND e.reversed_at IS NULL)
	       OR ($2 IN ('started', 'rejected') AND e.status = $2))
	  AND ($3 = '' OR e.environment = $3)
	  AND ($4 = '' OR e.app_id = $4)
	  AND ($5 = '' OR e.campaign_id = $5)
	  AND ($6::timestamptz IS NULL OR (e.started_at, e.id) < ($6::timestamptz, $7::text))
	ORDER BY e.started_at DESC, e.id DESC
	LIMIT $8`

func ListPublisherEngagements(ctx context.Context, q Querier, f models.TransactionFilter, after *models.PageCursor, limit int, ledger models.EarningsLedger) ([]models.PublisherEngagement, error) {
	var afterAt *time.Time
	var afterID string
	if after != nil {
		afterAt, afterID = &after.At, after.ID
	}
	rows, err := q.Query(ctx, listPublisherEngagementsSQL, f.PublisherID, f.Status, f.Environment, f.AppID, f.CampaignID,
		afterAt, afterID, limit, ledger.PayableAccountType, ledger.EngagementKeyPrefix)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.PublisherEngagement, error) {
		var e models.PublisherEngagement
		err := row.Scan(&e.ID, &e.Status, &e.StartedAt, &e.CompletedAt, &e.ReversedAt, &e.ReversalReason, &e.Environment,
			&e.AppID, &e.AppName, &e.PlacementID, &e.PlacementName, &e.CampaignID, &e.CampaignName, &e.BrandName,
			&e.RewardCredits, &e.EarnedPaise)
		return e, err
	})
}
