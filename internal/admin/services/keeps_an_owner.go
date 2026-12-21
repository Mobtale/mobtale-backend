package services

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
)

// keepsAnOwner refuses a change that takes u out of the active owners when
// it is the last one.
func keepsAnOwner(ctx context.Context, tx pgx.Tx, u models.DashboardUser) error {
	if u.TeamRole != models.TeamOwner || u.DisabledAt != nil {
		return nil
	}
	owners, err := repository.CountActiveOwners(ctx, tx, u.BrandID, u.PublisherID)
	if err != nil {
		return fmt.Errorf("count owners: %w", err)
	}
	if owners <= 1 {
		return models.ErrLastOwner
	}
	return nil
}
