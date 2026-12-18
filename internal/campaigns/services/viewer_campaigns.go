package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

// ViewerCampaigns returns one page of the campaigns v may see: a brand only
// its own, whatever brand the filter names.
func (s *Campaigns) ViewerCampaigns(ctx context.Context, v models.Viewer, filter models.ListFilter) (models.CampaignPage, error) {
	return s.ListCampaigns(ctx, rules.ScopeListFilter(filter, v))
}
