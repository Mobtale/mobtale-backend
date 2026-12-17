package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

type sessionResponse struct {
	SessionID    string    `json:"sessionId"`
	SessionToken string    `json:"sessionToken"`
	ExpiresAt    time.Time `json:"expiresAt"`
	Environment  string    `json:"environment"`
}

func newSessionResponse(issued models.IssuedSession) sessionResponse {
	return sessionResponse{
		SessionID:    issued.SessionID,
		SessionToken: issued.Token,
		ExpiresAt:    issued.ExpiresAt.UTC(),
		Environment:  issued.Environment,
	}
}
