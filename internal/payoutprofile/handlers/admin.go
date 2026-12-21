package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/payoutprofile/services"
)

// Admin lets Mobtale see a publisher's payout details, masked or in full.
type Admin struct {
	profiles *services.PayoutProfiles
	log      *slog.Logger
}

func NewAdmin(profiles *services.PayoutProfiles, log *slog.Logger) *Admin {
	return &Admin{profiles: profiles, log: log}
}
