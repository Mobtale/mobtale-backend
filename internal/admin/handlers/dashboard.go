package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/admin/services"
)

// Dashboard signs in admin and dashboard callers, records admin changes in
// the audit log and serves the dashboard user, audit and emergency stop routes.
type Dashboard struct {
	admin        *services.Admin
	log          *slog.Logger
	maxBodyBytes int64
}

func NewDashboard(admin *services.Admin, log *slog.Logger, maxBodyBytes int64) *Dashboard {
	return &Dashboard{admin: admin, log: log, maxBodyBytes: maxBodyBytes}
}
