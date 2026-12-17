package config

import (
	"errors"
	"os"
	"time"
)

const defaultEnvFile = ".env"

var (
	ErrMissingDatabaseURL      = errors.New("config: MOBTALE_DATABASE_URL is required")
	ErrPageSizeDefaultAboveMax = errors.New("config: MOBTALE_ADMIN_PAGE_SIZE_DEFAULT must not be above MOBTALE_ADMIN_PAGE_SIZE_MAX")
)

// Load reads .env (or the file named by MOBTALE_ENV_FILE), then the
// environment. Real environment variables override the file.
func Load() (Config, error) {
	envFile, envFileSet := os.LookupEnv("MOBTALE_ENV_FILE")
	if !envFileSet {
		envFile = defaultEnvFile
	}
	if err := loadEnvFile(envFile, envFileSet); err != nil {
		return Config{}, err
	}

	var r envReader
	cfg := Config{
		Env:         r.string("MOBTALE_ENV", "dev"),
		LogLevel:    r.string("MOBTALE_LOG_LEVEL", "info"),
		AutoMigrate: r.bool("MOBTALE_AUTO_MIGRATE", true),
		RedisURL:    r.string("MOBTALE_REDIS_URL", "redis://localhost:6379/0"),
		HTTP: HTTP{
			Addr:              r.string("MOBTALE_HTTP_ADDR", ":8080"),
			ReadHeaderTimeout: r.duration("MOBTALE_HTTP_READ_HEADER_TIMEOUT", 5*time.Second),
			ReadTimeout:       r.duration("MOBTALE_HTTP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:      r.duration("MOBTALE_HTTP_WRITE_TIMEOUT", 15*time.Second),
			IdleTimeout:       r.duration("MOBTALE_HTTP_IDLE_TIMEOUT", 60*time.Second),
			ShutdownTimeout:   r.duration("MOBTALE_HTTP_SHUTDOWN_TIMEOUT", 15*time.Second),
			ReadinessTimeout:  r.duration("MOBTALE_HTTP_READINESS_TIMEOUT", 2*time.Second),
			MaxBodyBytes:      int64(r.int("MOBTALE_HTTP_MAX_BODY_BYTES", 1<<20)),
		},
		Database: Database{
			URL:             r.string("MOBTALE_DATABASE_URL", ""),
			MaxConns:        int32(r.int("MOBTALE_DB_MAX_CONNS", 20)),
			MaxConnIdleTime: r.duration("MOBTALE_DB_MAX_CONN_IDLE_TIME", 5*time.Minute),
			PingTimeout:     r.duration("MOBTALE_DB_PING_TIMEOUT", 5*time.Second),
		},
		Admin: Admin{
			Token:           r.string("MOBTALE_ADMIN_TOKEN", ""),
			PageSizeDefault: r.int("MOBTALE_ADMIN_PAGE_SIZE_DEFAULT", 20),
			PageSizeMax:     r.int("MOBTALE_ADMIN_PAGE_SIZE_MAX", 100),
		},
		Session: Session{
			TTL:          r.duration("MOBTALE_SDK_SESSION_TTL", 15*time.Minute),
			RateWindow:   r.duration("MOBTALE_SDK_SESSION_RATE_WINDOW", time.Minute),
			PerAppLimit:  r.int("MOBTALE_SDK_SESSION_PER_APP_LIMIT", 600),
			PerUserLimit: r.int("MOBTALE_SDK_SESSION_PER_USER_LIMIT", 10),
		},
		SDK: SDK{
			MinVersion: r.version("MOBTALE_SDK_MIN_VERSION", "1.0.0"),
		},
		Credits: Credits{
			ValuePaise: int64(r.int("MOBTALE_CREDIT_VALUE_PAISE", 100)),
		},
		Campaigns: Campaigns{
			DayLocation: r.location("MOBTALE_CAMPAIGN_DAY_TIMEZONE", "Asia/Kolkata"),
		},
		Worker: Worker{
			LedgerIntegrityInterval: r.duration("MOBTALE_LEDGER_INTEGRITY_INTERVAL", time.Hour),
			SessionCleanupInterval:  r.duration("MOBTALE_SDK_SESSION_CLEANUP_INTERVAL", time.Hour),
			SessionRetention:        r.duration("MOBTALE_SDK_SESSION_RETENTION", 24*time.Hour),
			SessionCleanupBatch:     r.int("MOBTALE_SDK_SESSION_CLEANUP_BATCH", 1000),
			CampaignExpiryInterval:  r.duration("MOBTALE_CAMPAIGN_EXPIRY_INTERVAL", time.Minute),
			CampaignExpiryBatch:     r.int("MOBTALE_CAMPAIGN_EXPIRY_BATCH", 100),
		},
	}
	if cfg.Admin.PageSizeDefault > cfg.Admin.PageSizeMax {
		r.errs = append(r.errs, ErrPageSizeDefaultAboveMax)
	}
	if cfg.Database.URL == "" {
		r.errs = append(r.errs, ErrMissingDatabaseURL)
	}
	if err := r.err(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}
