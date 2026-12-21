package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

type announcementResponse struct {
	AnnouncementID string    `json:"announcementId"`
	Audience       string    `json:"audience"`
	Title          string    `json:"title"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"createdAt"`
}

func newAnnouncementResponse(a models.Announcement) announcementResponse {
	return announcementResponse{AnnouncementID: a.ID, Audience: a.Audience, Title: a.Title, Body: a.Body, CreatedAt: a.CreatedAt}
}
