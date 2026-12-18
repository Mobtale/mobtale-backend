package config

import (
	"fmt"
	"os"
	"strconv"
)

// optionalCount reads a whole number of 0 or more. Unset or empty gives nil.
func (r *envReader) optionalCount(key string) *int {
	raw := os.Getenv(key)
	if raw == "" {
		return nil
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 0 {
		r.errs = append(r.errs, fmt.Errorf("config: %s must be a whole number of 0 or more, or empty", key))
		return nil
	}
	return &v
}
