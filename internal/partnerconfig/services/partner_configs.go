package services

import "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"

type PartnerConfigs struct {
	placements    models.Placements
	blockedBrands models.BlockedBrands
	deprecations  models.DeprecationNotifier
	settings      models.Settings
}

// NewPartnerConfigs takes a nil deprecations when the deprecated-SDK notice
// is off.
func NewPartnerConfigs(placements models.Placements, blockedBrands models.BlockedBrands, deprecations models.DeprecationNotifier, settings models.Settings) *PartnerConfigs {
	return &PartnerConfigs{placements: placements, blockedBrands: blockedBrands, deprecations: deprecations, settings: settings}
}
