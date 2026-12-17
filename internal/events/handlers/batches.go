package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/events/services"
)

type Batches struct {
	events        *services.Events
	log           *slog.Logger
	maxBodyBytes  int64
	requesterFrom RequesterFunc
}

func NewBatches(events *services.Events, log *slog.Logger, maxBodyBytes int64, requesterFrom RequesterFunc) *Batches {
	return &Batches{events: events, log: log, maxBodyBytes: maxBodyBytes, requesterFrom: requesterFrom}
}
