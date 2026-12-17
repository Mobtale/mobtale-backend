package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

type createdEndpointResponse struct {
	EndpointID    string    `json:"endpointId"`
	PublisherID   string    `json:"publisherId"`
	Environment   string    `json:"environment"`
	URL           string    `json:"url"`
	CreatedAt     time.Time `json:"createdAt"`
	SigningSecret string    `json:"signingSecret"`
}

func newCreatedEndpointResponse(c models.CreatedEndpoint) createdEndpointResponse {
	e := c.Endpoint
	return createdEndpointResponse{
		EndpointID: e.ID, PublisherID: e.PublisherID, Environment: e.Environment,
		URL: e.URL, CreatedAt: e.CreatedAt.UTC(), SigningSecret: c.Secret,
	}
}
