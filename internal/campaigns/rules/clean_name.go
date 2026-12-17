package rules

import (
	"strings"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const maxNameRunes = 120

func CleanName(name string) (string, error) {
	cleaned := strings.TrimSpace(name)
	if cleaned == "" || utf8.RuneCountInString(cleaned) > maxNameRunes {
		return "", models.ErrInvalidName
	}
	return cleaned, nil
}
