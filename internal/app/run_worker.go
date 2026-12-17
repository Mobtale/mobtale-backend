package app

import (
	"context"
	"os"
	"os/signal"
	"sync"
	"syscall"

	"github.com/Mobtale/mobtale-backend/internal/jobs"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/platform/logging"
	sessionmodels "github.com/Mobtale/mobtale-backend/internal/session/models"
	sessionservices "github.com/Mobtale/mobtale-backend/internal/session/services"
	tenancyservices "github.com/Mobtale/mobtale-backend/internal/tenancy/services"
)

func RunWorker() int {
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

	log.Info("worker started", "env", cfg.Env)
	sessions := sessionservices.NewSessions(pool, sessionmodels.Settings{TTL: cfg.Session.TTL})
	var wg sync.WaitGroup
	tenancy := tenancyservices.NewTenancy(pool)
	campaigns := newCampaigns(pool, tenancy, cfg)
	decisioning := newDecisioningService(pool, tenancy, campaigns, cfg)
	events := NewEvents(pool, nil, nil, cfg)
	_, redemptions := NewWallet(pool, sessions, nil, cfg)
	webhooks := NewWebhooks(pool, cfg)
	if expiry := NewCreditExpiry(pool, sessions, redemptions, cfg); expiry != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			jobs.RunCreditExpiry(ctx, log, expiry, cfg.Worker.CreditExpiryInterval, cfg.Worker.CreditExpiryBatch)
		}()
	} else {
		log.Info("MOBTALE_CREDIT_EXPIRE_AFTER_DAYS is not set, so credits never expire")
	}
	wg.Add(8)
	if webhooks != nil {
		wg.Add(1)
		go func() {
			defer wg.Done()
			jobs.RunWebhookDelivery(ctx, log, webhooks, cfg.Worker.WebhookDeliveryInterval, cfg.Worker.WebhookDeliveryBatch)
		}()
	} else {
		log.Warn("MOBTALE_WEBHOOK_SIGNING_KEY is not set, so no webhooks are sent")
	}
	go func() {
		defer wg.Done()
		jobs.RunLedgerIntegrityCheck(ctx, log, ledgerservices.NewLedger(pool), cfg.Worker.LedgerIntegrityInterval)
	}()
	go func() {
		defer wg.Done()
		jobs.RunReconciliation(ctx, log, NewReconciliation(pool, cfg), cfg.Worker.ReconciliationInterval)
	}()
	go func() {
		defer wg.Done()
		jobs.RunSessionCleanup(ctx, log, sessions, cfg.Worker.SessionCleanupInterval, cfg.Worker.SessionRetention, cfg.Worker.SessionCleanupBatch)
	}()
	go func() {
		defer wg.Done()
		jobs.RunCampaignExpiry(ctx, log, campaigns, cfg.Worker.CampaignExpiryInterval, cfg.Worker.CampaignExpiryBatch)
	}()
	go func() {
		defer wg.Done()
		jobs.RunDecisionLogCleanup(ctx, log, decisioning, cfg.Worker.DecisionCleanupInterval, cfg.Worker.DecisionRetention, cfg.Worker.DecisionCleanupBatch)
	}()
	go func() {
		defer wg.Done()
		jobs.RunEventCleanup(ctx, log, events, cfg.Worker.EventCleanupInterval, cfg.Worker.EventRetention, cfg.Worker.EventCleanupBatch)
	}()
	go func() {
		defer wg.Done()
		jobs.RunEventRollup(ctx, log, events, cfg.Worker.EventRollupInterval, cfg.Worker.EventRollupLookback)
	}()
	go func() {
		defer wg.Done()
		jobs.RunRedemptionExpiry(ctx, log, redemptions, cfg.Worker.RedemptionExpiryInterval, cfg.Worker.RedemptionExpiryBatch)
	}()
	wg.Wait()
	log.Info("worker stopped")
	return 0
}
