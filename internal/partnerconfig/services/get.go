package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
)

// Get builds the config for the app a session belongs to. Lists are never
// nil, so the response always carries them.
func (c *PartnerConfigs) Get(ctx context.Context, requester models.Requester) (models.PartnerConfig, error) {
	placements, err := c.placements.AppPlacements(ctx, requester.AppID)
	if err != nil {
		return models.PartnerConfig{}, fmt.Errorf("placements: %w", err)
	}
	blocked, err := c.blockedBrands.BlockedBrandIDs(ctx, requester.PublisherID)
	if err != nil {
		return models.PartnerConfig{}, fmt.Errorf("blocked brands: %w", err)
	}
	if placements == nil {
		placements = []models.Placement{}
	}
	if blocked == nil {
		blocked = []string{}
	}
	return models.PartnerConfig{
		PartnerID:          requester.PublisherID,
		Environment:        requester.Environment,
		MinSDKVersion:      c.settings.MinSDKVersion,
		CacheTTL:           c.settings.CacheTTL,
		Credit:             c.settings.Credit,
		Theme:              c.settings.Theme,
		DailyCompletionCap: c.settings.DailyCompletionCap,
		Placements:         placements,
		BlockedBrandIDs:    blocked,
	}, nil
}
