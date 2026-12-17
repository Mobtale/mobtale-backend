package routes

import (
	"context"

	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
)

// Hands credits the user whose wallet a request reads: the SDK session's
// user, or the user a partner backend named.
func walletUserFrom(ctx context.Context) (string, bool) {
	if s, ok := sessionhandlers.SessionFrom(ctx); ok {
		return s.PartnerUserID, true
	}
	return sessionhandlers.PartnerUserFrom(ctx)
}
