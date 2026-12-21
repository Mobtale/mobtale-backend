package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// PublisherAppCredentials lists the API keys of one of the publisher's own apps, never their secrets.
func (t *Tenancy) PublisherAppCredentials(ctx context.Context, publisherID, appID string) ([]models.APICredential, error) {
	if err := t.requirePublisherApp(ctx, publisherID, appID); err != nil {
		return nil, err
	}
	return t.ListAppCredentials(ctx, appID)
}
