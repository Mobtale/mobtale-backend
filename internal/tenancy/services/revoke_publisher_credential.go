package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// RevokePublisherCredential revokes an API key of one of the publisher's own
// apps; another publisher's key reads as not found.
func (t *Tenancy) RevokePublisherCredential(ctx context.Context, publisherID, credentialID string) (models.APICredential, error) {
	appID, err := repository.FindCredentialApp(ctx, t.pool, credentialID)
	if err != nil {
		if errors.Is(err, models.ErrCredentialNotFound) {
			return models.APICredential{}, err
		}
		return models.APICredential{}, fmt.Errorf("find credential app: %w", err)
	}
	if err := t.requirePublisherApp(ctx, publisherID, appID); err != nil {
		if errors.Is(err, models.ErrAppNotFound) {
			return models.APICredential{}, models.ErrCredentialNotFound
		}
		return models.APICredential{}, err
	}
	return t.RevokeAPICredential(ctx, credentialID)
}
