package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/Mobtale/mobtale-backend/internal/jobs"
	ledgerservices "github.com/Mobtale/mobtale-backend/internal/ledger/services"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
	"github.com/Mobtale/mobtale-backend/internal/platform/logging"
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
	jobs.RunLedgerIntegrityCheck(ctx, log, ledgerservices.NewLedger(pool), cfg.Worker.LedgerIntegrityInterval)
	log.Info("worker stopped")
	return 0
}
