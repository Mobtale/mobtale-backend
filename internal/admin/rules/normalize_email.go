package rules

import (
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const maxEmailLength = 254

// NormalizeEmail trims and lower-cases an address and checks its shape: one
// @, something on each side, a dot in the domain and no spaces.
func NormalizeEmail(email string) (string, error) {
	e := strings.ToLower(strings.TrimSpace(email))
	local, domain, found := strings.Cut(e, "@")
	if !found || local == "" || len(e) > maxEmailLength || strings.ContainsAny(e, " \t\r\n") ||
		strings.Contains(domain, "@") || !strings.Contains(domain, ".") ||
		strings.HasPrefix(domain, ".") || strings.HasSuffix(domain, ".") {
		return "", models.ErrInvalidEmail
	}
	return e, nil
}
