package routes

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
	verificationmodels "github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// Hands the SDK session and device id that earlier middleware checked to
// verification, which keeps only a hash of the device id.
func verificationRequesterFrom(ctx context.Context) (verificationmodels.Requester, bool) {
	s, ok := sessionhandlers.SessionFrom(ctx)
	if !ok {
		return verificationmodels.Requester{}, false
	}
	client, ok := sdkclient.ClientFrom(ctx)
	if !ok {
		return verificationmodels.Requester{}, false
	}
	return verificationmodels.Requester{
		SessionID:     s.SessionID,
		PartnerUserID: s.PartnerUserID,
		PublisherID:   s.PublisherID,
		AppID:         s.AppID,
		Environment:   s.Environment,
		DeviceID:      client.DeviceID,
	}, true
}
