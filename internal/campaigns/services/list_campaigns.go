package services

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

// ListCampaigns returns one page, newest first, each with its money filled in.
func (s *Campaigns) ListCampaigns(ctx context.Context, filter models.ListFilter) (models.CampaignPage, error) {
	if filter.Status != "" && !rules.IsKnownStatus(filter.Status) {
		return models.CampaignPage{}, models.ErrInvalidListFilter
	}
	var after *models.PageCursor
	if filter.Cursor != "" {
		cursor, err := rules.DecodeCursor(filter.Cursor)
		if err != nil {
			return models.CampaignPage{}, err
		}
		after = &cursor
	}
	size := rules.PageSize(filter.Limit, s.settings.PageSizeDefault, s.settings.PageSizeMax)
	// One extra row tells whether another page follows.
	campaigns, err := repository.ListCampaigns(ctx, s.pool, filter.BrandID, filter.Status, after, size+1)
	if err != nil {
		return models.CampaignPage{}, err
	}
	page := models.CampaignPage{Items: campaigns}
	if len(campaigns) > size {
		page.Items = campaigns[:size]
		last := page.Items[size-1]
		page.NextCursor = rules.EncodeCursor(models.PageCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	now := time.Now()
	for i := range page.Items {
		if err := s.fillMoney(ctx, &page.Items[i], now); err != nil {
			return models.CampaignPage{}, err
		}
	}
	return page, nil
}
