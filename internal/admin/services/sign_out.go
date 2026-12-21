package services

import (
	"context"
	"fmt"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
	"github.com/Mobtale/mobtale-backend/internal/admin/repository"
	"github.com/Mobtale/mobtale-backend/internal/admin/rules"
)

// SignOut ends a session at once. Any other token, or none, changes nothing.
func (a *Admin) SignOut(ctx context.Context, token string) error {
	if !strings.HasPrefix(token, models.SessionTokenPrefix) {
		return nil
	}
	if err := repository.DeleteSession(ctx, a.pool, rules.HashToken(token)); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
