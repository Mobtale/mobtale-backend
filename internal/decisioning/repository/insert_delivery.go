package repository

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

const insertDeliverySQL = `
	INSERT INTO deliveries (id, decision_id, campaign_id, partner_user_id, publisher_id, app_id,
	                        placement_id, environment, rank, price_paise, reward_credits, expires_at, created_at)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)`

func InsertDelivery(ctx context.Context, q Querier, d models.Delivery) error {
	_, err := q.Exec(ctx, insertDeliverySQL, d.ID, d.DecisionID, d.CampaignID, d.PartnerUserID, d.PublisherID,
		d.AppID, d.PlacementID, d.Environment, d.Rank, d.PricePaise, d.RewardCredits, d.ExpiresAt, d.CreatedAt)
	return err
}
