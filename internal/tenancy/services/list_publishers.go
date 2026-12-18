package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

// ListPublishers returns one page of publishers in id order.
func (t *Tenancy) ListPublishers(ctx context.Context, req models.PageRequest) (models.PublisherPage, error) {
	size := rules.PageSize(req.Limit, t.settings.PageSizeDefault, t.settings.PageSizeMax)
	// One extra row tells whether another page follows.
	publishers, err := repository.ListPublishers(ctx, t.pool, req.After, size+1)
	if err != nil {
		return models.PublisherPage{}, fmt.Errorf("list publishers: %w", err)
	}
	page := models.PublisherPage{Publishers: publishers}
	if len(publishers) > size {
		page.Publishers = publishers[:size]
		page.NextAfter = page.Publishers[size-1].ID
	}
	return page, nil
}
