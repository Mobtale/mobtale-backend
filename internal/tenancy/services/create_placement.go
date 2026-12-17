package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

func (t *Tenancy) CreatePlacement(ctx context.Context, appID, name string, gigTypes []string) (models.Placement, error) {
	cleanedName, err := rules.CleanName(name)
	if err != nil {
		return models.Placement{}, err
	}
	cleanedGigTypes, err := rules.CleanGigTypes(gigTypes)
	if err != nil {
		return models.Placement{}, err
	}
	placement, err := repository.InsertPlacement(ctx, t.pool, models.Placement{
		ID:       rules.NewID(models.IDPrefixPlacement),
		AppID:    appID,
		Name:     cleanedName,
		GigTypes: cleanedGigTypes,
	})
	if err != nil {
		return models.Placement{}, fmt.Errorf("create placement: %w", err)
	}
	return placement, nil
}
