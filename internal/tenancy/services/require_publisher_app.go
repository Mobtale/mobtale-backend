package services

import (
	"context"
	"errors"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
)

// requirePublisherApp reports an app another publisher owns as not found,
// so a publisher can't learn which app ids exist.
func (t *Tenancy) requirePublisherApp(ctx context.Context, publisherID, appID string) error {
	owner, err := repository.FindAppPublisher(ctx, t.pool, appID)
	if err != nil {
		if errors.Is(err, models.ErrAppNotFound) {
			return err
		}
		return fmt.Errorf("find app owner: %w", err)
	}
	if owner != publisherID {
		return models.ErrAppNotFound
	}
	return nil
}
