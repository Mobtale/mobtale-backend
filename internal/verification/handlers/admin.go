package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/verification/services"
)

// Admin serves Mobtale operators' engagement routes.
type Admin struct {
	verification *services.Verification
	log          *slog.Logger
	maxBodyBytes int64
}

func NewAdmin(verification *services.Verification, log *slog.Logger, maxBodyBytes int64) *Admin {
	return &Admin{verification: verification, log: log, maxBodyBytes: maxBodyBytes}
}
