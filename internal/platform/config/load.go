package config

import (
	"errors"
	"time"
)

var ErrMissingDatabaseURL = errors.New("config: MOBTALE_DATABASE_URL is required")

func Load() (Config, error) {
	cfg := Config{
		Env:         envString("MOBTALE_ENV", "dev"),
		LogLevel:    envString("MOBTALE_LOG_LEVEL", "info"),
		AutoMigrate: envBool("MOBTALE_AUTO_MIGRATE", true),
		RedisURL:    envString("MOBTALE_REDIS_URL", "redis://localhost:6379/0"),
		HTTP: HTTP{
			Addr:              envString("MOBTALE_HTTP_ADDR", ":8080"),
			ReadHeaderTimeout: envDuration("MOBTALE_HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
			ReadTimeout:       envDuration("MOBTALE_HTTP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:      envDuration("MOBTALE_HTTP_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:       envDuration("MOBTALE_HTTP_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout:   envDuration("MOBTALE_HTTP_SHUTDOWN_TIMEOUT", 15*time.Second),
			ReadinessTimeout:  envDuration("MOBTALE_HTTP_READINESS_TIMEOUT", 2*time.Second),
			MaxBodyBytes:      int64(envInt("MOBTALE_HTTP_MAX_BODY_BYTES", 1<<20)),
		},
		Database: Database{
			URL:             envString("MOBTALE_DATABASE_URL", ""),
			MaxConns:        int32(envInt("MOBTALE_DB_MAX_CONNS", 20)),
			MaxConnIdleTime: envDuration("MOBTALE_DB_MAX_CONN_IDLE_TIME", 5*time.Minute),
			PingTimeout:     envDuration("MOBTALE_DB_PING_TIMEOUT", 5*time.Second),
		},
		Admin: Admin{
			Token: envString("MOBTALE_ADMIN_TOKEN", ""),
		},
		Worker: Worker{
			LedgerIntegrityInterval: envDuration("MOBTALE_LEDGER_INTEGRITY_INTERVAL", time.Hour),
		},
	}
	if cfg.Database.URL == "" {
		return Config{}, ErrMissingDatabaseURL
	}
	return cfg, nil
}
