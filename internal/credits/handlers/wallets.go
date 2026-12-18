package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/credits/services"
)

type Wallets struct {
	credits  *services.Credits
	log      *slog.Logger
	userFrom UserFunc
}

func NewWallets(credits *services.Credits, log *slog.Logger, userFrom UserFunc) *Wallets {
	return &Wallets{credits: credits, log: log, userFrom: userFrom}
}
