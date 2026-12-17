package app

import (
	partnerconfigmodels "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
	partnerconfigservices "github.com/Mobtale/mobtale-backend/internal/partnerconfig/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// NewPartnerConfigs builds what GET /v1/partner/config serves: placements and
// blocked brands from tenancy, everything else from configuration.
func NewPartnerConfigs(tenancy *tenancyservices.Tenancy, cfg config.Config) *partnerconfigservices.PartnerConfigs {
	source := PartnerConfigPlacements{Tenancy: tenancy}
	theme := cfg.PartnerConfig.Theme
	return partnerconfigservices.NewPartnerConfigs(source, source, partnerconfigmodels.Settings{
		CacheTTL:           cfg.PartnerConfig.CacheTTL,
		MinSDKVersion:      cfg.SDK.MinVersion.String(),
		DailyCompletionCap: cfg.Decisioning.UserDailyCompletionCap,
		Credit: partnerconfigmodels.Credit{
			Name:       cfg.Credits.Name,
			IconURL:    cfg.Credits.IconURL,
			ValuePaise: cfg.Credits.ValuePaise,
		},
		Theme: partnerconfigmodels.Theme{
			Mode:            theme.Mode,
			PrimaryColor:    theme.PrimaryColor,
			BackgroundColor: theme.BackgroundColor,
			TextColor:       theme.TextColor,
			FontFamily:      theme.FontFamily,
			CornerRadiusPx:  theme.CornerRadiusPx,
		},
	})
}
