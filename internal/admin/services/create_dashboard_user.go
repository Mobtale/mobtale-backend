package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// CreateDashboardUser returns the user with the only copy of its token.
func (a *Admin) CreateDashboardUser(ctx context.Context, in models.NewDashboardUser, now time.Time) (models.IssuedDashboardUser, error) {
	in, err := rules.ValidateNewUser(in)
	if err != nil {
		return models.IssuedDashboardUser{}, err
	}
	token := rules.NewToken()
	u := models.DashboardUser{
		ID: rules.NewID(models.IDPrefixDashboardUser), Name: in.Name, Role: in.Role,
		BrandID: in.BrandID, PublisherID: in.PublisherID,
		TokenPrefix: rules.VisibleTokenPrefix(token), TeamRole: models.TeamOwner, CreatedAt: now.UTC().Truncate(time.Microsecond),
	}
	if err := repository.InsertDashboardUser(ctx, a.pool, u, rules.HashToken(token)); err != nil {
		if errors.Is(err, models.ErrBrandNotFound) || errors.Is(err, models.ErrPublisherNotFound) {
			return models.IssuedDashboardUser{}, err
		}
		return models.IssuedDashboardUser{}, fmt.Errorf("insert dashboard user: %w", err)
	}
	return models.IssuedDashboardUser{User: u, Token: token}, nil
}
