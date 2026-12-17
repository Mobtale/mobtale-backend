package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

const insertEngagementSQL = `
	INSERT INTO engagements (id, delivery_id, campaign_id, partner_user_id, publisher_id, app_id, environment,
	                         device_id_hash, price_paise, reward_credits, started_at, start_token_expires_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	ON CONFLICT (delivery_id) DO NOTHING`

// InsertEngagement reports false when the delivery already has an engagement.
func InsertEngagement(ctx context.Context, q Querier, e models.Engagement) (bool, error) {
	tag, err := q.Exec(ctx, insertEngagementSQL, e.ID, e.DeliveryID, e.CampaignID, e.PartnerUserID, e.PublisherID,
		e.AppID, e.Environment, e.DeviceIDHash, e.PricePaise, e.RewardCredits, e.StartedAt, e.StartTokenExpiresAt)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}
