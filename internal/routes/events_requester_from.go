package routes

import (
	"context"

	eventmodels "github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
)

// Hands the SDK session and client headers that earlier middleware checked
// to events. The device id is left out: events do not need it.
func eventsRequesterFrom(ctx context.Context) (eventmodels.Requester, bool) {
	s, ok := sessionhandlers.SessionFrom(ctx)
	if !ok {
		return eventmodels.Requester{}, false
	}
	client, ok := sdkclient.ClientFrom(ctx)
	if !ok {
		return eventmodels.Requester{}, false
	}
	return eventmodels.Requester{
		SessionID:     s.SessionID,
		PartnerUserID: s.PartnerUserID,
		PublisherID:   s.PublisherID,
		AppID:         s.AppID,
		Environment:   s.Environment,
		SDKVersion:    client.Version.String(),
		Platform:      client.Platform,
	}, true
}
