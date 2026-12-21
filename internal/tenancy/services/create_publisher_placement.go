package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// CreatePublisherPlacement adds a placement to one of the publisher's own apps.
func (t *Tenancy) CreatePublisherPlacement(ctx context.Context, publisherID, appID, name string, gigTypes []string) (models.Placement, error) {
	if err := t.requirePublisherApp(ctx, publisherID, appID); err != nil {
		return models.Placement{}, err
	}
	return t.CreatePlacement(ctx, appID, name, gigTypes)
}
