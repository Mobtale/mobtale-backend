package repository

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const insertCampaignSQL = `
	INSERT INTO campaigns (id, brand_id, name, gig_type, price_paise, reward_credits,
	                       daily_budget_paise, budget_account_id, starts_at, ends_at, creative, poll)
	VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`

func InsertCampaign(ctx context.Context, q Querier, c models.Campaign) error {
	creative, err := json.Marshal(c.Creative)
	if err != nil {
		return fmt.Errorf("encode creative: %w", err)
	}
	poll, err := json.Marshal(c.Poll)
	if err != nil {
		return fmt.Errorf("encode poll: %w", err)
	}
	_, err = q.Exec(ctx, insertCampaignSQL, c.ID, c.BrandID, c.Name, c.GigType, c.PricePaise, c.RewardCredits,
		c.DailyBudgetPaise, c.BudgetAccountID, c.StartsAt, c.EndsAt, creative, poll)
	if isForeignKeyViolation(err) {
		return models.ErrBrandNotFound
	}
	return err
}
