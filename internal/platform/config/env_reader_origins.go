package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"
)

// origins reads a comma-separated list like https://gigs.mobtale.com. Each must
// be a bare origin: https, or http only on localhost for local development.
func (r *envReader) origins(key string) []string {
	raw := os.Getenv(key)
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var list []string
	for _, part := range strings.Split(raw, ",") {
		origin := strings.TrimSpace(part)
		if !isBrowserOrigin(origin) {
			r.errs = append(r.errs, fmt.Errorf("config: %s must list origins like https://gigs.mobtale.com (http only for localhost), separated by commas; %q is not one", key, origin))
			return nil
		}
		list = append(list, origin)
	}
	return list
}

func isBrowserOrigin(value string) bool {
	u, err := url.Parse(value)
	if err != nil || u.Host == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return false
	}
	if strings.HasSuffix(value, "/") || strings.ContainsAny(value, "*?#") {
		return false
	}
	host := u.Hostname()
	isLocal := host == "localhost" || host == "127.0.0.1"
	return u.Scheme == "https" || (u.Scheme == "http" && isLocal)
}
