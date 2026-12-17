package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	campaignservices "github.com/Mobtale/mobtale-backend/internal/campaigns/services"
	creditservices "github.com/Mobtale/mobtale-backend/internal/credits/services"
	decisioningservices "github.com/Mobtale/mobtale-backend/internal/decisioning/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
	verificationmodels "github.com/Mobtale/mobtale-backend/internal/verification/models"
	verificationservices "github.com/Mobtale/mobtale-backend/internal/verification/services"
)

// NewVerification is nil when decisioning is (no signing key): with no
// deliveries to start, there is nothing to verify.
func NewVerification(pool *pgxpool.Pool, decisioning *decisioningservices.Decisioning, campaigns *campaignservices.Campaigns, tenancy *tenancyservices.Tenancy, credits *creditservices.Credits, cfg config.Config) *verificationservices.Verification {
	if decisioning == nil {
		return nil
	}
	return verificationservices.NewVerification(pool, VerificationDeliveries{Decisioning: decisioning},
		VerificationCampaigns{Campaigns: campaigns, Tenancy: tenancy}, VerificationWallet{Credits: credits},
		verificationmodels.Settings{
			SigningKey:          []byte(cfg.Decisioning.SigningKey),
			StartTokenTTL:       cfg.Verification.StartTokenTTL,
			MinWatchBasisPoints: int64(cfg.Verification.MinWatchBasisPoints),
		})
}
