package services

import "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"

type PartnerConfigs struct {
	placements    models.Placements
	blockedBrands models.BlockedBrands
	settings      models.Settings
}

func NewPartnerConfigs(placements models.Placements, blockedBrands models.BlockedBrands, settings models.Settings) *PartnerConfigs {
	return &PartnerConfigs{placements: placements, blockedBrands: blockedBrands, settings: settings}
}
