package app

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// DecisioningCampaigns hands the campaigns module's servable campaigns to
// decisioning, so neither module imports the other.
type DecisioningCampaigns struct {
	Campaigns *campaignservices.Campaigns
}

func (d DecisioningCampaigns) ServableCandidates(ctx context.Context, placementID string, now time.Time) ([]decisioningmodels.Candidate, error) {
	campaigns, err := d.Campaigns.ServableCampaignsForPlacement(ctx, placementID, now)
	if err != nil {
		return nil, err
	}
	candidates := make([]decisioningmodels.Candidate, len(campaigns))
	for i, c := range campaigns {
		creative, err := json.Marshal(c.Creative)
		if err != nil {
			return nil, fmt.Errorf("encode creative of %s: %w", c.ID, err)
		}
		poll, err := json.Marshal(c.Poll)
		if err != nil {
			return nil, fmt.Errorf("encode poll of %s: %w", c.ID, err)
		}
		candidates[i] = decisioningmodels.Candidate{
			CampaignID: c.ID, BrandID: c.BrandID, GigType: c.GigType, PricePaise: c.PricePaise,
			RewardCredits: c.RewardCredits, BudgetPaise: c.BudgetPaise, DailyBudgetPaise: c.DailyBudgetPaise, SpentTodayPaise: c.SpentTodayPaise,
			VideoDurationMs: c.Creative.DurationMs, Creative: creative, Poll: poll,
		}
	}
	return candidates, nil
}
