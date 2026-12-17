// Package config loads settings from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds everything the API and worker need at start-up.
type Config struct {
	Env             string        // "dev", "staging", "production"
	HTTPAddr        string        // e.g. ":8080"
	DatabaseURL     string        // Postgres connection string
	RedisURL        string        // e.g. "redis://localhost:6379/0"
	AutoMigrate     bool          // apply migrations on start-up (dev and staging)
	ShutdownTimeout time.Duration // graceful shutdown window
	LogLevel        string        // "debug", "info", "warn", "error"
}

// Load reads the environment. Missing required values are an error, so a
// misconfigured deploy fails fast instead of running half-broken.
func Load() (Config, error) {
	c := Config{
		Env:             get("MOBTALE_ENV", "dev"),
		HTTPAddr:        get("MOBTALE_HTTP_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("MOBTALE_DATABASE_URL"),
		RedisURL:        get("MOBTALE_REDIS_URL", "redis://localhost:6379/0"),
		AutoMigrate:     getBool("MOBTALE_AUTO_MIGRATE", true),
		ShutdownTimeout: getDuration("MOBTALE_SHUTDOWN_TIMEOUT", 15*time.Second),
		LogLevel:        get("MOBTALE_LOG_LEVEL", "info"),
	}
	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("config: MOBTALE_DATABASE_URL is required")
	}
	return c, nil
}

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getBool(key string, def bool) bool {
	if v, err := strconv.ParseBool(os.Getenv(key)); err == nil {
		return v
	}
	return def
}

func getDuration(key string, def time.Duration) time.Duration {
	if v, err := time.ParseDuration(os.Getenv(key)); err == nil {
		return v
	}
	return def
}
