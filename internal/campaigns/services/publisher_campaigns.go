package services

import (
	"context"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

// PublisherCampaigns returns one page, newest first, of the campaigns that
// target the publisher's placements, each with its phase at now.
func (s *Campaigns) PublisherCampaigns(ctx context.Context, filter models.PublisherCampaignFilter, now time.Time) (models.PublisherCampaignPage, error) {
	if filter.Phase != "" && !rules.IsKnownPhase(filter.Phase) {
		return models.PublisherCampaignPage{}, models.ErrInvalidPhase
	}
	var after *models.PageCursor
	if filter.Cursor != "" {
		cursor, err := rules.DecodeCursor(filter.Cursor)
		if err != nil {
			return models.PublisherCampaignPage{}, err
		}
		after = &cursor
	}
	size := rules.PageSize(filter.Limit, s.settings.PageSizeDefault, s.settings.PageSizeMax)
	// One extra row tells whether another page follows.
	campaigns, err := repository.ListPublisherCampaigns(ctx, s.pool, filter.PublisherID, filter.Phase, now, after, size+1)
	if err != nil {
		return models.PublisherCampaignPage{}, fmt.Errorf("list publisher campaigns: %w", err)
	}
	page := models.PublisherCampaignPage{Items: campaigns}
	if len(campaigns) > size {
		page.Items = campaigns[:size]
		last := page.Items[size-1]
		page.NextCursor = rules.EncodeCursor(models.PageCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	for i := range page.Items {
		c := &page.Items[i]
		c.Phase = rules.PhaseOf(c.Status, c.StartsAt, c.EndsAt, now)
	}
	return page, nil
}
