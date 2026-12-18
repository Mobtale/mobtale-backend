package handlers

import (
	"log/slog"

	"github.com/Mobtale/mobtale-backend/internal/partnerconfig/services"
)

type PartnerConfigs struct {
	configs       *services.PartnerConfigs
	log           *slog.Logger
	requesterFrom RequesterFunc
}

func NewPartnerConfigs(configs *services.PartnerConfigs, log *slog.Logger, requesterFrom RequesterFunc) *PartnerConfigs {
	return &PartnerConfigs{configs: configs, log: log, requesterFrom: requesterFrom}
}
