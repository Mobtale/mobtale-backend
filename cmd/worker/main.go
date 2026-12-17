// Command worker runs Mobtale's background jobs: event processing, rollups,
// webhook delivery, budget pacing, reconciliation and settlement.
//
// For now it runs the ledger integrity check on a schedule. The other jobs are
// added as their modules are built.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/ledger"
	"github.com/Mobtale/mobtale-backend/internal/platform/config"
	"github.com/Mobtale/mobtale-backend/internal/platform/db"
)

const integrityInterval = 1 * time.Hour

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(log); err != nil {
		log.Error("worker stopped", "error", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	if cfg.AutoMigrate {
		if err := db.Migrate(ctx, pool); err != nil {
			return err
		}
	}

	l := ledger.New(pool)
	log.Info("worker started", "env", cfg.Env)

	checkIntegrity(ctx, log, l)
	ticker := time.NewTicker(integrityInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			log.Info("worker shutting down")
			return nil
		case <-ticker.C:
			checkIntegrity(ctx, log, l)
		}
	}
}

func checkIntegrity(ctx context.Context, log *slog.Logger, l *ledger.Ledger) {
	issues, err := l.CheckIntegrity(ctx)
	if err != nil {
		log.Error("ledger integrity check failed to run", "error", err)
		return
	}
	if len(issues) > 0 {
		// This must alert a human. Wire it to paging once alerts are set up.
		log.Error("LEDGER INTEGRITY ISSUES", "count", len(issues), "issues", issues)
		return
	}
	log.Info("ledger integrity ok")
}
