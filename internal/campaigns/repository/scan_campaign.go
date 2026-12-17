package repository

import (
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

// scanCampaign reads one row shaped by campaignSelect. Money fields that live
// in the ledger are left at zero.
func scanCampaign(row pgx.Row) (models.Campaign, error) {
	var c models.Campaign
	var creative, poll []byte
	err := row.Scan(&c.ID, &c.BrandID, &c.Name, &c.GigType, &c.Status, &c.PricePaise, &c.RewardCredits,
		&c.DailyBudgetPaise, &c.BudgetAccountID, &c.StartsAt, &c.EndsAt, &creative, &poll,
		&c.CreatedAt, &c.UpdatedAt, &c.EndedAt, &c.RefundedAt, &c.PlacementIDs)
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
