package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// ActiveEndpoints returns where a publisher's webhooks go now, one endpoint
// for each environment that has one, sandbox first.
func (w *Webhooks) ActiveEndpoints(ctx context.Context, publisherID string) ([]models.Endpoint, error) {
	endpoints := []models.Endpoint{}
	for _, environment := range models.EnvironmentsInOrder {
		endpoint, found, err := w.ActiveEndpoint(ctx, publisherID, environment)
		if err != nil {
			return nil, err
		}
		if found {
			endpoints = append(endpoints, endpoint)
		}
	}
	return endpoints, nil
}
