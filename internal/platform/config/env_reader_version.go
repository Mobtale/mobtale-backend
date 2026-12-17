package config

import (
	"fmt"
	"os"

	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
)

func (r *envReader) version(key, fallback string) sdkclient.Version {
	raw := os.Getenv(key)
	if raw == "" {
		raw = fallback
	}
	v, err := sdkclient.ParseVersion(raw)
	if err != nil {
		r.errs = append(r.errs, fmt.Errorf("config: %s must be a version like 1.2.3", key))
	}
	return v
}
