package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/events/services"
)

// Reports serves admins the daily event summaries the worker rolls up.
type Reports struct {
	events *services.Events
	log    *slog.Logger
}

func NewReports(events *services.Events, log *slog.Logger) *Reports {
	return &Reports{events: events, log: log}
}
