package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type publisherResponse struct {
	PublisherID string    `json:"publisherId"`
	Name        string    `json:"name"`
	CreatedAt   time.Time `json:"createdAt"`
}

func newPublisherResponse(p models.Publisher) publisherResponse {
	return publisherResponse{PublisherID: p.ID, Name: p.Name, CreatedAt: p.CreatedAt}
}
