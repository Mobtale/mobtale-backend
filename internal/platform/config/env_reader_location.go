package config

import (
	"fmt"
	"os"
	"time"
	// Embeds the time zone database so zone names work on hosts without one.
	_ "time/tzdata"
)

func (r *envReader) location(key, fallback string) *time.Location {
	raw := os.Getenv(key)
	if raw == "" {
		raw = fallback
	}
	loc, err := time.LoadLocation(raw)
	if err != nil {
		r.errs = append(r.errs, fmt.Errorf("config: %s must be a time zone name like Asia/Kolkata", key))
		return time.UTC
	}
	return loc
}
