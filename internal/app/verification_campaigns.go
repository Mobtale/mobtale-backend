package app

import (
	"context"
	"fmt"

	campaignmodels "github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
	verificationmodels "github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// VerificationCampaigns hands verification a campaign's terms and its
// brand's name from the campaigns and tenancy modules.
type VerificationCampaigns struct {
	Campaigns *campaignservices.Campaigns
	Tenancy   *tenancyservices.Tenancy
}

func (v VerificationCampaigns) CampaignTerms(ctx context.Context, campaignID string) (verificationmodels.CampaignTerms, error) {
	c, err := v.Campaigns.GetCampaign(ctx, campaignID)
	if err != nil {
		return verificationmodels.CampaignTerms{}, err
	}
	names, err := v.Tenancy.BrandNames(ctx, []string{c.BrandID})
	if err != nil {
		return verificationmodels.CampaignTerms{}, fmt.Errorf("brand name: %w", err)
	}
	options := make([]string, len(c.Poll.Options))
	for i, o := range c.Poll.Options {
		options[i] = o.ID
	}
	return verificationmodels.CampaignTerms{
		ID: c.ID, Active: c.Status == campaignmodels.StatusActive, BrandName: names[c.BrandID],
		BudgetAccountID: c.BudgetAccountID, VideoDurationMs: int64(c.Creative.DurationMs), PollOptionIDs: options,
	}, nil
}
