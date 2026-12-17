package config

import (
	"fmt"
	"os"
	"time"
)

func (r *envReader) duration(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := time.ParseDuration(raw)
	if err != nil || v <= 0 {
		r.errs = append(r.errs, fmt.Errorf("config: %s must be a duration above 0, like 15s or 5m", key))
		return fallback
	}
	return v
}
