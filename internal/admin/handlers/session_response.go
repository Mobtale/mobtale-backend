package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

type sessionResponse struct {
	SessionToken string        `json:"sessionToken"`
	ExpiresAt    time.Time     `json:"expiresAt"`
	User         actorResponse `json:"user"`
}

func newSessionResponse(s models.Session) sessionResponse {
	return sessionResponse{SessionToken: s.Token, ExpiresAt: s.ExpiresAt, User: newActorResponse(s.Actor)}
}
