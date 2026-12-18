package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// endpointResponse is an endpoint without its signing secret, which is shown
// only when the endpoint is set.
type endpointResponse struct {
	EndpointID  string    `json:"endpointId"`
	PublisherID string    `json:"publisherId"`
	Environment string    `json:"environment"`
	URL         string    `json:"url"`
	CreatedAt   time.Time `json:"createdAt"`
}

func newEndpointResponse(e models.Endpoint) endpointResponse {
	return endpointResponse{EndpointID: e.ID, PublisherID: e.PublisherID, Environment: e.Environment, URL: e.URL, CreatedAt: e.CreatedAt.UTC()}
}
