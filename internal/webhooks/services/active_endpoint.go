package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	"github.com/Mobtale/mobtale-backend/internal/webhooks/repository"
)

// ActiveEndpoint returns where a publisher's webhooks for one environment go,
// or false when none is set.
func (w *Webhooks) ActiveEndpoint(ctx context.Context, publisherID, environment string) (models.Endpoint, bool, error) {
	return repository.FindActiveEndpoint(ctx, w.pool, publisherID, environment)
}
