package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const findCampaignSQL = `
	SELECT c.id, c.brand_id, c.name, c.gig_type, c.status, c.price_paise, c.reward_credits,
	       c.budget_account_id, c.starts_at, c.ends_at, c.creative, c.poll, c.created_at, c.updated_at,
	       COALESCE(array_agg(cp.placement_id ORDER BY cp.placement_id)
	                FILTER (WHERE cp.placement_id IS NOT NULL), '{}')
	FROM campaigns c
	LEFT JOIN campaign_placements cp ON cp.campaign_id = c.id
	WHERE c.id = $1
	GROUP BY c.id`

// BudgetPaise is left at zero: the budget lives in the ledger.
func FindCampaign(ctx context.Context, q Querier, id string) (models.Campaign, error) {
	var c models.Campaign
	var creative, poll []byte
	err := q.QueryRow(ctx, findCampaignSQL, id).Scan(&c.ID, &c.BrandID, &c.Name, &c.GigType, &c.Status,
		&c.PricePaise, &c.RewardCredits, &c.BudgetAccountID, &c.StartsAt, &c.EndsAt, &creative, &poll,
		&c.CreatedAt, &c.UpdatedAt, &c.PlacementIDs)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Campaign{}, models.ErrCampaignNotFound
	}
	if err != nil {
		return models.Campaign{}, err
	}
	if err := json.Unmarshal(creative, &c.Creative); err != nil {
		return models.Campaign{}, fmt.Errorf("decode creative: %w", err)
	}
	if err := json.Unmarshal(poll, &c.Poll); err != nil {
		return models.Campaign{}, fmt.Errorf("decode poll: %w", err)
	}
	return c, nil
}
