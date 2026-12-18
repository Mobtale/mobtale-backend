package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/payouts/services"
)

// Admin serves the admin routes that pay publishers and show what they are owed.
type Admin struct {
	payouts      *services.Payouts
	log          *slog.Logger
	maxBodyBytes int64
}

func NewAdmin(payouts *services.Payouts, log *slog.Logger, maxBodyBytes int64) *Admin {
	return &Admin{payouts: payouts, log: log, maxBodyBytes: maxBodyBytes}
}
