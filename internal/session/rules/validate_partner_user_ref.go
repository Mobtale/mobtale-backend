package rules

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/session/models"
)

const maxPartnerUserRefRunes = 128

// The ref is stored as given: it is the partner's ID, not ours to reshape.
// An "@" is refused because it means an email address is being sent, and no
// personal data may reach Mobtale.
func ValidatePartnerUserRef(ref string) error {
	n := utf8.RuneCountInString(ref)
	if n == 0 || n > maxPartnerUserRefRunes || strings.TrimSpace(ref) != ref || strings.Contains(ref, "@") {
		return models.ErrInvalidPartnerUserRef
	}
	for _, r := range ref {
		if unicode.IsControl(r) {
			return models.ErrInvalidPartnerUserRef
		}
	}
	return nil
}
