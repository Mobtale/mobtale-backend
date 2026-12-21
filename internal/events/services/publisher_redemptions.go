package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/repository"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

var knownRedemptionStatuses = []string{models.RedemptionReserved, models.RedemptionConfirmed, models.RedemptionCancelled, models.RedemptionExpired}

// PublisherRedemptions returns one page of the credits a publisher's users
// spent or held for orders, newest first.
func (s *Events) PublisherRedemptions(ctx context.Context, f models.TransactionFilter) (models.RedemptionPage, error) {
	after, err := pageStart(f, knownRedemptionStatuses)
	if err != nil {
		return models.RedemptionPage{}, err
	}
	size := rules.PageSize(f.Limit, s.settings.PageSizeDefault, s.settings.PageSizeMax)
	// One extra row tells whether another page follows.
	items, err := repository.ListPublisherRedemptions(ctx, s.pool, f, after, size+1)
	if err != nil {
		return models.RedemptionPage{}, fmt.Errorf("list publisher redemptions: %w", err)
	}
	page := models.RedemptionPage{Items: items}
	if len(items) > size {
		page.Items = items[:size]
		last := page.Items[size-1]
		page.NextCursor = rules.EncodeCursor(models.PageCursor{At: last.CreatedAt, ID: last.ID})
	}
	return page, nil
}
