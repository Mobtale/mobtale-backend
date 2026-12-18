package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// Authenticate maps a bearer token to the bootstrap super admin or to an
// enabled dashboard user. Anything else is ErrInvalidToken.
func (a *Admin) Authenticate(ctx context.Context, token string) (models.Actor, error) {
	if rules.IsBootstrapToken(token, a.settings.BootstrapToken) {
		return models.Actor{ID: models.BootstrapActorID, Name: "Bootstrap token", Role: models.RoleSuperAdmin}, nil
	}
	if !strings.HasPrefix(token, models.TokenPrefix) {
		return models.Actor{}, models.ErrInvalidToken
	}
	u, err := repository.FindActiveUserByTokenHash(ctx, a.pool, rules.HashToken(token))
	if err != nil {
		if errors.Is(err, models.ErrInvalidToken) {
			return models.Actor{}, err
		}
		return models.Actor{}, fmt.Errorf("find dashboard user: %w", err)
	}
	return models.Actor{ID: u.ID, Name: u.Name, Role: u.Role, BrandID: u.BrandID, PublisherID: u.PublisherID}, nil
}
