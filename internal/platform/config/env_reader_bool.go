package config

import (
	"fmt"
	"os"
	"strconv"
)

func (r *envReader) bool(key string, fallback bool) bool {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.ParseBool(raw)
	if err != nil {
		r.errs = append(r.errs, fmt.Errorf("config: %s must be true or false", key))
		return fallback
	}
	return v
}
