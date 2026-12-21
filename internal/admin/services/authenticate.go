package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// Authenticate maps a bearer token to the bootstrap super admin, an enabled
// dashboard user's own token, or a signed-in session that has not expired.
// Anything else is ErrInvalidToken.
func (a *Admin) Authenticate(ctx context.Context, token string) (models.Actor, error) {
	if rules.IsBootstrapToken(token, a.settings.BootstrapToken) {
		return models.Actor{ID: models.BootstrapActorID, Name: "Bootstrap token", Role: models.RoleSuperAdmin, TeamRole: models.TeamOwner}, nil
	}
	var u models.DashboardUser
	var err error
	switch {
	case strings.HasPrefix(token, models.TokenPrefix):
		u, err = repository.FindActiveUserByTokenHash(ctx, a.pool, rules.HashToken(token))
	case strings.HasPrefix(token, models.SessionTokenPrefix):
		u, err = repository.FindSessionUser(ctx, a.pool, rules.HashToken(token), time.Now())
	default:
		return models.Actor{}, models.ErrInvalidToken
	}
	if err != nil {
		if errors.Is(err, models.ErrInvalidToken) {
			return models.Actor{}, err
		}
		return models.Actor{}, fmt.Errorf("find dashboard user: %w", err)
	}
	return rules.ActorOf(u), nil
}
