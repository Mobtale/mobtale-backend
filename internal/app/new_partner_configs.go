package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	partnerconfigmodels "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
	partnerconfigservices "github.com/Mobtale/mobtale-backend/internal/partnerconfig/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

// NewPartnerConfigs builds what GET /v1/partner/config serves: placements and
// blocked brands from tenancy, everything else from configuration. The
// deprecated-SDK notice is on when webhooks are and a deprecation line is set.
func NewPartnerConfigs(pool *pgxpool.Pool, tenancy *tenancyservices.Tenancy, cfg config.Config) *partnerconfigservices.PartnerConfigs {
	source := PartnerConfigPlacements{Tenancy: tenancy}
	theme := cfg.PartnerConfig.Theme
	var deprecations partnerconfigmodels.DeprecationNotifier
	if cfg.SDK.DeprecatedBelow != nil {
		deprecations = NewSDKDeprecationNotices(pool, NewWebhooks(pool, cfg))
	}
	return partnerconfigservices.NewPartnerConfigs(source, source, deprecations, partnerconfigmodels.Settings{
		CacheTTL:           cfg.PartnerConfig.CacheTTL,
		MinSDKVersion:      cfg.SDK.MinVersion.String(),
		DailyCompletionCap: cfg.Decisioning.UserDailyCompletionCap,
		DeprecatedBelow:    cfg.SDK.DeprecatedBelow,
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
