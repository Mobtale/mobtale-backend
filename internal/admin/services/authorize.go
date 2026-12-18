package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// Authorize signs the token in and checks its role is one of allowed: a bad
// token is ErrInvalidToken and a role not allowed ErrForbidden.
func (a *Admin) Authorize(ctx context.Context, token string, allowed []string) (models.Actor, error) {
	actor, err := a.Authenticate(ctx, token)
	if err != nil {
		return models.Actor{}, err
	}
	if !rules.HasRole(actor, allowed) {
		return models.Actor{}, models.ErrForbidden
	}
	return actor, nil
}
