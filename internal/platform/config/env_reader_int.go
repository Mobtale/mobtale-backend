package config

import (
	"fmt"
	"os"
	"strconv"
)

func (r *envReader) int(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v <= 0 {
		r.errs = append(r.errs, fmt.Errorf("config: %s must be a whole number above 0", key))
		return fallback
	}
	return v
}
