package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// Admin serves the admin routes that set where webhooks go.
type Admin struct {
	webhooks     *services.Webhooks
	log          *slog.Logger
	maxBodyBytes int64
}

func NewAdmin(webhooks *services.Webhooks, log *slog.Logger, maxBodyBytes int64) *Admin {
	return &Admin{webhooks: webhooks, log: log, maxBodyBytes: maxBodyBytes}
}
