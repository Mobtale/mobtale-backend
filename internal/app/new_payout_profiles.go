package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	payoutprofilemodels "github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
	payoutprofileservices "github.com/Mobtale/mobtale-backend/internal/payoutprofile/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
)

// NewPayoutProfiles is nil when no payout profile key is set: the routes are
// then off rather than storing bank details unsealed.
func NewPayoutProfiles(pool *pgxpool.Pool, cfg config.Config) *payoutprofileservices.PayoutProfiles {
	if len(cfg.PayoutProfiles.Key) == 0 {
		return nil
	}
	return payoutprofileservices.NewPayoutProfiles(pool, PayoutProfileNotifications{Notices: NewNotices(pool, cfg.Admin)}, payoutprofilemodels.Settings{
		Key: cfg.PayoutProfiles.Key, KeyVersion: cfg.PayoutProfiles.KeyVersion,
	})
}
