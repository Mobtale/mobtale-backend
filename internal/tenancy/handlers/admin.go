package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

type Admin struct {
	tenancy      *services.Tenancy
	log          *slog.Logger
	maxBodyBytes int64
}

func NewAdmin(tenancy *services.Tenancy, log *slog.Logger, maxBodyBytes int64) *Admin {
	return &Admin{tenancy: tenancy, log: log, maxBodyBytes: maxBodyBytes}
}
