package routes

import (
	"context"

	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
)

// Hands the SDK session that the session module checked to decisioning.
func decisioningRequesterFrom(ctx context.Context) (decisioningmodels.Requester, bool) {
	s, ok := sessionhandlers.SessionFrom(ctx)
	if !ok {
		return decisioningmodels.Requester{}, false
	}
	return decisioningmodels.Requester{
		SessionID:     s.SessionID,
		PartnerUserID: s.PartnerUserID,
		PublisherID:   s.PublisherID,
		AppID:         s.AppID,
		Environment:   s.Environment,
	}, true
}
