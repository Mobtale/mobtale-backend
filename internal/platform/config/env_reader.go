package config

import "errors"

// envReader reads settings and collects every bad value, so a typo in .env
// stops startup with a clear message instead of silently using a default.
type envReader struct {
	errs []error
}

func (r *envReader) err() error {
	return errors.Join(r.errs...)
}
