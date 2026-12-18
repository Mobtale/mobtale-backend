package handlers

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// RequesterFunc returns the SDK session and device that earlier middleware
// checked. Routes supply it, so this module does not depend on the session
// module.
type RequesterFunc func(ctx context.Context) (models.Requester, bool)
