package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

func (t *Tenancy) CreateApp(ctx context.Context, publisherID, name, platform string) (models.App, error) {
	cleaned, err := rules.CleanName(name)
	if err != nil {
		return models.App{}, err
	}
	if err := rules.ValidatePlatform(platform); err != nil {
		return models.App{}, err
	}
	app, err := repository.InsertApp(ctx, t.pool, models.App{
		ID:          rules.NewID(models.IDPrefixApp),
		PublisherID: publisherID,
		Name:        cleaned,
		Platform:    platform,
	})
	if err != nil {
		return models.App{}, fmt.Errorf("create app: %w", err)
	}
	return app, nil
}
