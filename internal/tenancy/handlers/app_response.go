package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

type appResponse struct {
	AppID       string    `json:"appId"`
	PublisherID string    `json:"publisherId"`
	Name        string    `json:"name"`
	Platform    string    `json:"platform"`
	CreatedAt   time.Time `json:"createdAt"`
}

func newAppResponse(a models.App) appResponse {
	return appResponse{AppID: a.ID, PublisherID: a.PublisherID, Name: a.Name, Platform: a.Platform, CreatedAt: a.CreatedAt}
}
