package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/notices/models"
)

type notificationResponse struct {
	NotificationID string    `json:"notificationId"`
	Kind           string    `json:"kind"`
	Title          string    `json:"title"`
	Body           string    `json:"body"`
	Link           string    `json:"link,omitempty"`
	CreatedAt      time.Time `json:"createdAt"`
}

func newNotificationResponse(n models.Notification) notificationResponse {
	return notificationResponse{NotificationID: n.ID, Kind: n.Kind, Title: n.Title, Body: n.Body, Link: n.Link, CreatedAt: n.CreatedAt}
}
