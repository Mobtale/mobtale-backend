package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

type messageResponse struct {
	MessageID   string    `json:"messageId"`
	AuthorName  string    `json:"authorName"`
	FromMobtale bool      `json:"fromMobtale"`
	Body        string    `json:"body"`
	CreatedAt   time.Time `json:"createdAt"`
}

func newMessageResponse(m models.Message) messageResponse {
	return messageResponse{MessageID: m.ID, AuthorName: m.AuthorName, FromMobtale: m.FromMobtale, Body: m.Body, CreatedAt: m.CreatedAt}
}
