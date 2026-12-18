package routes

import (
	"context"

	partnerconfigmodels "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
)

// Hands the partner app of the SDK session that earlier middleware checked to
// the partner config.
func partnerConfigRequesterFrom(ctx context.Context) (partnerconfigmodels.Requester, bool) {
	s, ok := sessionhandlers.SessionFrom(ctx)
	if !ok {
		return partnerconfigmodels.Requester{}, false
	}
	return partnerconfigmodels.Requester{PublisherID: s.PublisherID, AppID: s.AppID, Environment: s.Environment}, true
}
