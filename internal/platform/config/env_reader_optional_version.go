package config

import (
	"fmt"
	"os"

	"github.com/Mobtale/mobtale-backend/internal/platform/sdkclient"
)

// optionalVersion reads a version like 1.2.3. Unset or empty gives nil.
func (r *envReader) optionalVersion(key string) *sdkclient.Version {
	raw := os.Getenv(key)
	if raw == "" {
		return nil
	}
	v, err := sdkclient.ParseVersion(raw)
	if err != nil {
		r.errs = append(r.errs, fmt.Errorf("config: %s must be a version like 1.2.3, or empty", key))
		return nil
	}
	return &v
}
