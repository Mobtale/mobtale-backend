package rules

import (
	"net/url"

	"github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// ValidateEndpointURL accepts an absolute https URL with a host and no user
// info. http is accepted only when allowInsecure is set, for local development.
func ValidateEndpointURL(raw string, allowInsecure bool) error {
	if raw == "" || len(raw) > models.MaxURLLength {
		return models.ErrInvalidURL
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil || u.Fragment != "" {
		return models.ErrInvalidURL
	}
	if u.Scheme == "https" || (allowInsecure && u.Scheme == "http") {
		return nil
	}
	return models.ErrInvalidURL
}
