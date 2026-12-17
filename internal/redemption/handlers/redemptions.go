package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/redemption/services"
)

type Redemptions struct {
	redemptions  *services.Redemptions
	log          *slog.Logger
	maxBodyBytes int64
	callerFrom   CallerFunc
}

func NewRedemptions(redemptions *services.Redemptions, log *slog.Logger, maxBodyBytes int64, callerFrom CallerFunc) *Redemptions {
	return &Redemptions{redemptions: redemptions, log: log, maxBodyBytes: maxBodyBytes, callerFrom: callerFrom}
}
