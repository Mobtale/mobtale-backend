package app

import (
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	webhookservices "github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// NewWebhooks is nil when no webhook signing key is set: webhooks are off.
func NewWebhooks(pool *pgxpool.Pool, cfg config.Config) *webhookservices.Webhooks {
	w := cfg.Webhooks
	if w.SigningKey == "" {
		return nil
	}
	return webhookservices.NewWebhooks(pool, webhookservices.NewHTTPSender(w.AllowPrivateAddresses), webhookmodels.Settings{
		SigningKey:            w.SigningKey,
		Timeout:               w.Timeout,
		MaxAttempts:           w.MaxAttempts,
		RetryBase:             w.RetryBase,
		RetryMax:              w.RetryMax,
		Lease:                 w.Lease,
		AllowInsecureURLs:     w.AllowInsecureURLs,
		AllowPrivateAddresses: w.AllowPrivateAddresses,
	})
}
