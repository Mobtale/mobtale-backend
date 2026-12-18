package rules

import (
	"net/netip"
	"net/url"
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// ValidateEndpointURL accepts an absolute https URL with a host and no user
// info. http is accepted only when allowInsecure is set, and an IP address
// that is not public, or a local host name, only when allowPrivate is set;
// both are for local development. A public name can still resolve to a
// private address, so the sender checks every address it connects to as
// well.
func ValidateEndpointURL(raw string, allowInsecure, allowPrivate bool) error {
	if raw == "" || len(raw) > models.MaxURLLength {
		return models.ErrInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" {
		return models.ErrInvalidURL
	}
	if u.Scheme != "https" && !(allowInsecure && u.Scheme == "http") {
		return models.ErrInvalidURL
	}
	host := u.Hostname()
	if host == "" {
		return models.ErrInvalidURL
	}
	if allowPrivate {
		return nil
	}
	if ip, err := netip.ParseAddr(strings.Trim(host, "[]")); err == nil {
		if !IsPublicAddress(ip) {
			return models.ErrPrivateURL
		}
		return nil
	}
	if IsLocalHostName(host) || !strings.Contains(host, ".") {
		return models.ErrPrivateURL
	}
	return nil
}
