package routes

import (
	"context"

	partnerconfigmodels "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
	sessionhandlers "github.com/Mobtale/mobtale-backend/internal/session/handlers"
)

// Hands the partner app of the SDK session that earlier middleware checked,
// and the SDK that sent the request, to the partner config.
func partnerConfigRequesterFrom(ctx context.Context) (partnerconfigmodels.Requester, bool) {
	s, ok := sessionhandlers.SessionFrom(ctx)
	if !ok {
		return partnerconfigmodels.Requester{}, false
	}
	client, ok := sdkclient.ClientFrom(ctx)
	if !ok {
		return partnerconfigmodels.Requester{}, false
	}
	return partnerconfigmodels.Requester{
		PublisherID: s.PublisherID, AppID: s.AppID, Environment: s.Environment,
		SDKVersion: client.Version, Platform: client.Platform,
	}, true
}
