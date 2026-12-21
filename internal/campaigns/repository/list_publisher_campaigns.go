package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// Joining through the publisher's own apps keeps other publishers'
// placements out of each row. The phase conditions match rules.PhaseOf at
// $3. A nil after starts at the newest.
const listPublisherCampaignsSQL = `
	SELECT c.id, c.name, c.brand_id, b.name, c.gig_type, c.status, c.reward_credits,
	       c.starts_at, c.ends_at, c.created_at,
	       array_agg(p.id ORDER BY p.id), array_agg(p.name ORDER BY p.id),
	       array_agg(a.id ORDER BY p.id), array_agg(a.name ORDER BY p.id)
	FROM campaigns c
	JOIN brands b ON b.id = c.brand_id
	JOIN campaign_placements cp ON cp.campaign_id = c.id
	JOIN placements p ON p.id = cp.placement_id
	JOIN apps a ON a.id = p.app_id
	WHERE a.publisher_id = $1
	  AND c.status <> 'draft'
	  AND ($2::text = ''
	       OR ($2 = 'ended' AND (c.status = 'ended' OR (c.status = 'active' AND c.ends_at <= $3)))
	       OR ($2 = 'paused' AND c.status = 'paused')
	       OR ($2 = 'upcoming' AND c.status = 'active' AND c.starts_at > $3 AND (c.ends_at IS NULL OR c.ends_at > $3))
	       OR ($2 = 'running' AND c.status = 'active' AND c.starts_at <= $3 AND (c.ends_at IS NULL OR c.ends_at > $3)))
	  AND ($4::timestamptz IS NULL OR (c.created_at, c.id) < ($4::timestamptz, $5::text))
	GROUP BY c.id, b.name
	ORDER BY c.created_at DESC, c.id DESC
	LIMIT $6`

// ListPublisherCampaigns lists, newest first, the campaigns that are not
// drafts and target at least one of the publisher's placements.
func ListPublisherCampaigns(ctx context.Context, q Querier, publisherID, phase string, now time.Time, after *models.PageCursor, limit int) ([]models.PublisherCampaign, error) {
	var afterAt *time.Time
	var afterID string
	if after != nil {
		afterAt, afterID = &after.CreatedAt, after.ID
	}
	rows, err := q.Query(ctx, listPublisherCampaignsSQL, publisherID, phase, now, afterAt, afterID, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.PublisherCampaign, error) {
		var c models.PublisherCampaign
		var placementIDs, placementNames, appIDs, appNames []string
		err := row.Scan(&c.ID, &c.Name, &c.BrandID, &c.BrandName, &c.GigType, &c.Status, &c.RewardCredits,
			&c.StartsAt, &c.EndsAt, &c.CreatedAt, &placementIDs, &placementNames, &appIDs, &appNames)
		if err != nil {
			return c, err
		}
		c.Placements = make([]models.PlacementRef, len(placementIDs))
		for i := range placementIDs {
			c.Placements[i] = models.PlacementRef{ID: placementIDs[i], Name: placementNames[i], AppID: appIDs[i], AppName: appNames[i]}
		}
		return c, nil
	})
}
