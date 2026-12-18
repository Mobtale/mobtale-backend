package services

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
)

type Decisioning struct {
	pool       *pgxpool.Pool
	campaigns  models.CampaignSource
	placements models.PlacementSource
	brands     models.BrandSource
	control    models.DeliveryControl
	settings   models.Settings
}

func NewDecisioning(pool *pgxpool.Pool, campaigns models.CampaignSource, placements models.PlacementSource, brands models.BrandSource, control models.DeliveryControl, settings models.Settings) *Decisioning {
	return &Decisioning{pool: pool, campaigns: campaigns, placements: placements, brands: brands, control: control, settings: settings}
}
