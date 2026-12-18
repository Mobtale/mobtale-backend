package rules

import (
	"strings"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/admin/models"
)

func CleanReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > models.MaxReasonLength {
		return "", models.ErrInvalidReason
	}
	return reason, nil
}
