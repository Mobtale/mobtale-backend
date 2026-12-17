package app

import (
	"context"

	decisioningmodels "github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	eventmodels "github.com/Mobtale/mobtale-backend/internal/events/models"
)

// EventsDeliveries lets events check deliveryIds with decisioning. With
// decisioning off (no signing key) no delivery can be checked, so events are
// kept without a link.
type EventsDeliveries struct {
	Decisioning *decisioningservices.Decisioning
}

func (e EventsDeliveries) IssuedDeliveryID(ctx context.Context, token string, r eventmodels.Requester) (string, bool, error) {
	if e.Decisioning == nil {
		return "", false, nil
	}
	return e.Decisioning.IssuedDeliveryID(ctx, token, decisioningmodels.Requester{
		SessionID:     r.SessionID,
		PartnerUserID: r.PartnerUserID,
		PublisherID:   r.PublisherID,
		AppID:         r.AppID,
		Environment:   r.Environment,
	})
}
