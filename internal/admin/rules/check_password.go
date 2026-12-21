package rules

import (
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

const (
	minPasswordRunes = 10
	// bcrypt reads at most 72 bytes; 128 runes of plain ASCII is still over
	// that, so longer passwords are cut by bcrypt, not refused.
	maxPasswordRunes = 128
)

func CheckPassword(password string) error {
	if n := utf8.RuneCountInString(password); n < minPasswordRunes || n > maxPasswordRunes {
		return models.ErrInvalidPassword
	}
	return nil
}
