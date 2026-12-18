package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
	"github.com/Mobtale/mobtale-backend/internal/payouts/repository"
	"github.com/Mobtale/mobtale-backend/internal/payouts/rules"
)

// ListPayouts returns one page of the payouts recorded to a publisher,
// newest first.
func (s *Payouts) ListPayouts(ctx context.Context, publisherID string, req models.PageRequest) (models.PayoutPage, error) {
	var after *models.PageCursor
	if req.Cursor != "" {
		cursor, err := rules.DecodeCursor(req.Cursor)
		if err != nil {
			return models.PayoutPage{}, err
		}
		after = &cursor
	}
	size := rules.PageSize(req.Limit, s.settings.PageSizeDefault, s.settings.PageSizeMax)
	// One extra row tells whether another page follows.
	payouts, err := repository.ListPayouts(ctx, s.pool, publisherID, after, size+1)
	if err != nil {
		return models.PayoutPage{}, fmt.Errorf("list payouts: %w", err)
	}
	page := models.PayoutPage{Items: payouts}
	if len(payouts) > size {
		page.Items = payouts[:size]
		last := page.Items[size-1]
		page.NextCursor = rules.EncodeCursor(models.PageCursor{CreatedAt: last.CreatedAt, ID: last.ID})
	}
	return page, nil
}
