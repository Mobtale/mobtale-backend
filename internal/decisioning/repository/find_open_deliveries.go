package repository

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

const findOpenDeliveriesSQL = `
	SELECT DISTINCT ON (campaign_id)
	       id, decision_id, campaign_id, partner_user_id, publisher_id, app_id, placement_id,
	       environment, rank, price_paise, reward_credits, expires_at, created_at
	FROM deliveries
	WHERE partner_user_id = $1 AND placement_id = $2 AND completed_at IS NULL AND expires_at > $3
	ORDER BY campaign_id, expires_at DESC`

// FindOpenDeliveries returns the user's open deliveries on a placement, the
// latest per campaign, keyed by campaign id.
func FindOpenDeliveries(ctx context.Context, q Querier, partnerUserID, placementID string, now time.Time) (map[string]models.Delivery, error) {
	rows, err := q.Query(ctx, findOpenDeliveriesSQL, partnerUserID, placementID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	open := map[string]models.Delivery{}
	for rows.Next() {
		var d models.Delivery
		if err := rows.Scan(&d.ID, &d.DecisionID, &d.CampaignID, &d.PartnerUserID, &d.PublisherID, &d.AppID,
			&d.PlacementID, &d.Environment, &d.Rank, &d.PricePaise, &d.RewardCredits, &d.ExpiresAt, &d.CreatedAt); err != nil {
			return nil, err
		}
		open[d.CampaignID] = d
	}
	return open, rows.Err()
}
