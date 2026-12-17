package handlers

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

// RequesterFunc returns the SDK session that an earlier middleware checked.
// Routes supply it, so this module does not depend on the session module.
type RequesterFunc func(ctx context.Context) (models.Requester, bool)
