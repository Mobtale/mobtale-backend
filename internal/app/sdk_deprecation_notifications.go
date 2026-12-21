package app

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	noticemodels "github.com/Mobtale/mobtale-backend/internal/notices/models"
	noticeservices "github.com/Mobtale/mobtale-backend/internal/notices/services"
	partnerconfigmodels "github.com/Mobtale/mobtale-backend/internal/partnerconfig/models"
)

// SDKDeprecationNotifications tells a publisher in its dashboard, once for
// each app, environment, platform and SDK version, that the app sends from
// an SDK that will stop being supported. sent skips the write after the
// first time on this server; the dedupe key keeps it once across servers.
type SDKDeprecationNotifications struct {
	Pool    *pgxpool.Pool
	Notices *noticeservices.Notices
	sent    *sync.Map
}

func NewSDKDeprecationNotifications(pool *pgxpool.Pool, notices *noticeservices.Notices) SDKDeprecationNotifications {
	return SDKDeprecationNotifications{Pool: pool, Notices: notices, sent: &sync.Map{}}
}

func (n SDKDeprecationNotifications) SDKDeprecated(ctx context.Context, d partnerconfigmodels.Deprecation) error {
	key := fmt.Sprintf("%s:%s:%s:%s:%s", noticemodels.KindSDKOutdated, d.AppID, d.Environment, d.Platform, d.SDKVersion)
	if _, done := n.sent.Load(key); done {
		return nil
	}
	err := n.Notices.Notify(ctx, n.Pool, noticemodels.NewNotification{
		Owner: noticemodels.Owner{Kind: noticemodels.OwnerPublisher, ID: d.PublisherID},
		Kind:  noticemodels.KindSDKOutdated,
		Title: "An app is on an outdated SDK",
		Body: fmt.Sprintf("One of your %s apps sends events from Mobtale SDK %s in %s. Versions below %s will stop being supported, so please update the SDK.",
			d.Platform, d.SDKVersion, d.Environment, d.DeprecatedBelow),
		Link:      "/publisher",
		DedupeKey: key,
	}, time.Now())
	if err != nil {
		return err
	}
	n.sent.Store(key, struct{}{})
	return nil
}
