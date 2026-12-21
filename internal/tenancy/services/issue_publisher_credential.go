package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

// IssuePublisherCredential issues an API key for one of the publisher's own
// apps; its secret is returned this once.
func (t *Tenancy) IssuePublisherCredential(ctx context.Context, publisherID, appID, environment string) (models.IssuedCredential, error) {
	if err := t.requirePublisherApp(ctx, publisherID, appID); err != nil {
		return models.IssuedCredential{}, err
	}
	return t.IssueAPICredential(ctx, appID, environment)
}
