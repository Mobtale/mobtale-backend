package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

const findDeliverySQL = `
	SELECT id, decision_id, campaign_id, partner_user_id, publisher_id, app_id, placement_id,
	       environment, rank, price_paise, reward_credits, expires_at, created_at
	FROM deliveries WHERE id = $1`

// An unknown id is ErrDeliveryInvalid, the same as a bad signature, so a
// caller learns nothing from guessing ids.
func FindDelivery(ctx context.Context, q Querier, id string) (models.Delivery, error) {
	var d models.Delivery
	err := q.QueryRow(ctx, findDeliverySQL, id).Scan(&d.ID, &d.DecisionID, &d.CampaignID, &d.PartnerUserID,
		&d.PublisherID, &d.AppID, &d.PlacementID, &d.Environment, &d.Rank, &d.PricePaise, &d.RewardCredits,
		&d.ExpiresAt, &d.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Delivery{}, models.ErrDeliveryInvalid
	}
	return d, err
}
