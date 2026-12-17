package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

type Partner struct {
	tenancy *services.Tenancy
	log     *slog.Logger
}

func NewPartner(tenancy *services.Tenancy, log *slog.Logger) *Partner {
	return &Partner{tenancy: tenancy, log: log}
}
