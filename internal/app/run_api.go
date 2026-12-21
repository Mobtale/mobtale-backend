package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/platform/httpx"
	"github.com/Mobtale/mobtale-backend/internal/platform/logging"
	"github.com/Mobtale/mobtale-backend/internal/routes"
	sessionmodels "github.com/Mobtale/mobtale-backend/internal/session/models"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
)

func RunAPI() int {
	cfg, err := config.Load()
	if err != nil {
		logging.New("error").Error("load config", "error", err)
		return 1
	}
	log := logging.New(cfg.LogLevel)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.Database)
	if err != nil {
		log.Error("open database", "error", err)
		return 1
	}
	defer pool.Close()

	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, pool); err != nil {
			log.Error("migrate", "error", err)
			return 1
		}
	}

	tenancy := newTenancy(pool, cfg)
	campaigns := newCampaigns(pool, tenancy, cfg)
	decisioning := NewDecisioning(pool, tenancy, campaigns, cfg)
	if decisioning == nil {
		log.Warn("MOBTALE_DELIVERY_SIGNING_KEY is not set, so ad requests and engagements are off")
	}
	sessions := sessionservices.NewSessions(pool, sessionmodels.Settings{
		TTL:          cfg.Session.TTL,
		RateWindow:   cfg.Session.RateWindow,
		PerAppLimit:  cfg.Session.PerAppLimit,
		PerUserLimit: cfg.Session.PerUserLimit,
		DayZone:      cfg.Campaigns.DayLocation.String(),
	})
	webhooks := NewWebhooks(pool, cfg)
	if webhooks == nil {
		log.Warn("MOBTALE_WEBHOOK_SIGNING_KEY is not set, so partner webhooks are off")
	}
	notices := NewWebhookNotices(webhooks, sessions)
	if len(cfg.Browser.AllowedOrigins) == 0 {
		log.Warn("MOBTALE_BROWSER_ALLOWED_ORIGINS is not set, so the hosted Gig UI can't call the API from a browser")
	}
	credits, redemptions := NewWallet(pool, sessions, notices, cfg)
	verification := NewVerification(pool, decisioning, campaigns, tenancy, credits, NewCreditReversals(pool, credits, redemptions), notices, cfg)
	handler := routes.Build(log, routes.Dependencies{
		Pool:             pool,
		ReadinessTimeout: cfg.HTTP.ReadinessTimeout,
		MaxBodyBytes:     cfg.HTTP.MaxBodyBytes,
		AdminToken:       cfg.Admin.Token,
		Admin:            NewAdmin(pool, cfg.Admin),
		Tenancy:          tenancy,
		Sessions:         sessions,
		Campaigns:        campaigns,
		Decisioning:      decisioning,
		Verification:     verification,
		Credits:          credits,
		Redemptions:      redemptions,
		Events:           NewEvents(pool, decisioning, verification, cfg),
		PartnerConfigs:   NewPartnerConfigs(pool, tenancy, cfg),
		Payouts:          NewPayouts(pool, cfg.Admin),
		Notices:          NewNotices(pool, cfg.Admin),
		Support:          NewSupport(pool, cfg.Admin),
		PayoutProfiles:   NewPayoutProfiles(pool, cfg),
		Webhooks:         webhooks,
		MinSDKVersion:    cfg.SDK.MinVersion,
		CORS:             httpx.NewCORSPolicy(cfg.Browser.AllowedOrigins, cfg.Browser.PreflightMaxAge),
	})
	server := newHTTPServer(cfg.HTTP, handler)
	if err := serveUntilStopped(ctx, server, cfg.HTTP.ShutdownTimeout, log); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error("api stopped", "error", err)
		return 1
	}
	return 0
}
