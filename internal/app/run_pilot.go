package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/pilot"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/platform/logging"
)

// productionEnv is the MOBTALE_ENV value the pilot refuses to run in, since
// it writes tenants, money and payouts.
const productionEnv = "production"

var (
	errPilotInProduction = errors.New("the pilot seeds tenants and records payouts, so it does not run when MOBTALE_ENV is production")
	errPilotNeedsAdmin   = errors.New("the pilot needs MOBTALE_ADMIN_TOKEN, the same one the API uses")
)

// RunPilot plays one gig against a running API and worker, from seeding to
// payout, then checks the books in the database they share.
func RunPilot() int {
	cfg, err := config.Load()
	if err != nil {
		logging.New("error").Error("load config", "error", err)
		return 1
	}
	log := logging.New(cfg.LogLevel)
	if cfg.Env == productionEnv {
		log.Error("pilot refused", "error", errPilotInProduction)
		return 1
	}
	if cfg.Admin.Token == "" {
		log.Error("pilot refused", "error", errPilotNeedsAdmin)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	receiver := pilot.NewWebhookReceiver()
	listener, err := net.Listen("tcp", cfg.Pilot.WebhookListenAddr)
	if err != nil {
		log.Error("listen for webhooks", "error", err)
		return 1
	}
	server := &http.Server{Handler: receiver, ReadHeaderTimeout: cfg.HTTP.ReadHeaderTimeout}
	go func() {
		if err := server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("webhook receiver stopped", "error", err)
		}
	}()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
	}()

	runID, err := pilot.NewRunID()
	if err != nil {
		log.Error("pilot", "error", err)
		return 1
	}
	client := pilot.NewClient(cfg.Pilot.BaseURL, cfg.Pilot.RequestTimeout)
	run := pilot.NewRun(cfg.Pilot, cfg.Admin.Token, cfg.SDK.MinVersion.String(), cfg.Campaigns.DayLocation, client, receiver, runID, time.Now)
	if err := run.Walk(ctx, log); err != nil {
		log.Error("pilot failed", "error", err)
		return 1
	}

	pool, err := db.Open(ctx, cfg.Database)
	if err != nil {
		log.Error("open database", "error", err)
		return 1
	}
	defer pool.Close()
	if err := checkPilotBooks(ctx, pool, cfg); err != nil {
		log.Error("pilot failed", "step", "check the books", "error", err)
		return 1
	}
	log.Info("pilot passed", "run", runID)
	return 0
}
