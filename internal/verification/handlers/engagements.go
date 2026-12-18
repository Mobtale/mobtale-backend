package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/verification/services"
)

type Engagements struct {
	verification  *services.Verification
	log           *slog.Logger
	maxBodyBytes  int64
	requesterFrom RequesterFunc
}

func NewEngagements(verification *services.Verification, log *slog.Logger, maxBodyBytes int64, requesterFrom RequesterFunc) *Engagements {
	return &Engagements{verification: verification, log: log, maxBodyBytes: maxBodyBytes, requesterFrom: requesterFrom}
}
