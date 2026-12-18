package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	partnerconfigmodels "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
	webhookservices "github.com/Mobtale/mobtale-backend/internal/webhooks/services"
)

// SDKDeprecationNotices writes sdk.deprecated once for each app, environment,
// platform and SDK version. The outbox's dedupe key keeps it once across
// servers; sent skips the write after the first time on this server.
type SDKDeprecationNotices struct {
	Pool     *pgxpool.Pool
	Webhooks *webhookservices.Webhooks
	sent     *sync.Map
}

// NewSDKDeprecationNotices is a nil notifier when webhooks are off, so
// partner config can test it against nil.
func NewSDKDeprecationNotices(pool *pgxpool.Pool, webhooks *webhookservices.Webhooks) partnerconfigmodels.DeprecationNotifier {
	if webhooks == nil {
		return nil
	}
	return SDKDeprecationNotices{Pool: pool, Webhooks: webhooks, sent: &sync.Map{}}
}

func (n SDKDeprecationNotices) SDKDeprecated(ctx context.Context, d partnerconfigmodels.Deprecation) error {
	key := fmt.Sprintf("%s:%s:%s:%s:%s", webhookmodels.EventSDKDeprecated, d.AppID, d.Environment, d.Platform, d.SDKVersion)
	if _, done := n.sent.Load(key); done {
		return nil
	}
	now := time.Now()
	err := pgx.BeginFunc(ctx, n.Pool, func(tx pgx.Tx) error {
		return n.Webhooks.Enqueue(ctx, tx, webhookmodels.NewEvent{
			PublisherID: d.PublisherID,
			Environment: d.Environment,
			Type:        webhookmodels.EventSDKDeprecated,
			DedupeKey:   key,
			Data: map[string]any{
				"appId": d.AppID, "platform": d.Platform, "sdkVersion": d.SDKVersion,
				"deprecatedBelow": d.DeprecatedBelow, "minSdkVersion": d.MinSDKVersion,
			},
		}, now)
	})
	if err != nil {
		return err
	}
	n.sent.Store(key, struct{}{})
	return nil
}
