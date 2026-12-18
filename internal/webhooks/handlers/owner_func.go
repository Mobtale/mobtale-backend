package handlers

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// OwnerFunc returns the partner that earlier middleware authenticated, or
// false when there is none.
type OwnerFunc func(ctx context.Context) (models.Owner, bool)
