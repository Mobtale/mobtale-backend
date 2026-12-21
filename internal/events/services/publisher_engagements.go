package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

var knownEngagementStatuses = []string{models.EngagementStarted, models.EngagementVerified, models.EngagementRejected, models.EngagementReversed}

// PublisherEngagements returns one page of a publisher's engagements, newest started first.
func (s *Events) PublisherEngagements(ctx context.Context, f models.TransactionFilter) (models.EngagementPage, error) {
	after, err := pageStart(f, knownEngagementStatuses)
	if err != nil {
		return models.EngagementPage{}, err
	}
	size := rules.PageSize(f.Limit, s.settings.PageSizeDefault, s.settings.PageSizeMax)
	// One extra row tells whether another page follows.
	items, err := repository.ListPublisherEngagements(ctx, s.pool, f, after, size+1, s.settings.EarningsLedger)
	if err != nil {
		return models.EngagementPage{}, fmt.Errorf("list publisher engagements: %w", err)
	}
	page := models.EngagementPage{Items: items}
	if len(items) > size {
		page.Items = items[:size]
		last := page.Items[size-1]
		page.NextCursor = rules.EncodeCursor(models.PageCursor{At: last.StartedAt, ID: last.ID})
	}
	return page, nil
}
