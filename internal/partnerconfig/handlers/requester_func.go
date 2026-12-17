package handlers

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
)

// RequesterFunc returns the partner app of the SDK session that earlier
// middleware checked. Routes supply it, so this module does not depend on session.
type RequesterFunc func(ctx context.Context) (models.Requester, bool)
