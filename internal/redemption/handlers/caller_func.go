package handlers

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

// CallerFunc returns the partner a request acts for, from its checked API
// secret. Routes supply it, so this module does not depend on tenancy.
type CallerFunc func(ctx context.Context) (models.Caller, bool)
