package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/repository"
	"github.com/Mobtale/mobtale-backend/internal/tenancy/rules"
)

func (t *Tenancy) CreatePublisher(ctx context.Context, name string) (models.Publisher, error) {
	cleaned, err := rules.CleanName(name)
	if err != nil {
		return models.Publisher{}, err
	}
	publisher, err := repository.InsertPublisher(ctx, t.pool, models.Publisher{ID: rules.NewID(models.IDPrefixPublisher), Name: cleaned})
	if err != nil {
		return models.Publisher{}, fmt.Errorf("create publisher: %w", err)
	}
	return publisher, nil
}
