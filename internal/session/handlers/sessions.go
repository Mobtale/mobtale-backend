package handlers

import (
	"context"
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
	"github.com/Mobtale/mobtale-backend/internal/session/services"
)

// PartnerFunc returns the partner that an earlier middleware authenticated.
// Routes supply it, so this module does not depend on tenancy.
type PartnerFunc func(ctx context.Context) (models.Partner, bool)

type Sessions struct {
	sessions     *services.Sessions
	log          *slog.Logger
	maxBodyBytes int64
	partnerFrom  PartnerFunc
}

func NewSessions(sessions *services.Sessions, log *slog.Logger, maxBodyBytes int64, partnerFrom PartnerFunc) *Sessions {
	return &Sessions{sessions: sessions, log: log, maxBodyBytes: maxBodyBytes, partnerFrom: partnerFrom}
}
