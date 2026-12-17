package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

type eventRequest struct {
	EventID      string         `json:"eventId"`
	Sequence     *int64         `json:"sequence"`
	Name         string         `json:"name"`
	OccurredAt   time.Time      `json:"occurredAt"`
	DeliveryID   string         `json:"deliveryId"`
	EngagementID string         `json:"engagementId"`
	Properties   map[string]any `json:"properties"`
}

func (e eventRequest) event() models.Event {
	return models.Event{
		EventID: e.EventID, Sequence: e.Sequence, Name: e.Name, OccurredAt: e.OccurredAt,
		DeliveryToken: e.DeliveryID, EngagementID: e.EngagementID, Properties: e.Properties,
	}
}
