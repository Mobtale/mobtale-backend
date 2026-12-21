package rules

import (
	"strings"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

func CleanBody(body string) (string, error) {
	cleaned := strings.TrimSpace(body)
	if runes := utf8.RuneCountInString(cleaned); runes == 0 || runes > models.BodyMaxRunes {
		return "", models.ErrInvalidMessage
	}
	return cleaned, nil
}
