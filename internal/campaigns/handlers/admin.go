package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/services"
)

type Admin struct {
	campaigns    *services.Campaigns
	log          *slog.Logger
	maxBodyBytes int64
}

func NewAdmin(campaigns *services.Campaigns, log *slog.Logger, maxBodyBytes int64) *Admin {
	return &Admin{campaigns: campaigns, log: log, maxBodyBytes: maxBodyBytes}
}
