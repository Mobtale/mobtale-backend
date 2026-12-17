package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/services"
)

type AdRequests struct {
	decisioning   *services.Decisioning
	log           *slog.Logger
	maxBodyBytes  int64
	requesterFrom RequesterFunc
}

func NewAdRequests(decisioning *services.Decisioning, log *slog.Logger, maxBodyBytes int64, requesterFrom RequesterFunc) *AdRequests {
	return &AdRequests{decisioning: decisioning, log: log, maxBodyBytes: maxBodyBytes, requesterFrom: requesterFrom}
}
