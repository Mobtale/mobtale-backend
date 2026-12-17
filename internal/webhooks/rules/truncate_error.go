package rules

import "github.com/Mobtale/mobtale-backend/internal/webhooks/models"

// TruncateError keeps the start of an attempt's error, cut on a character boundary.
func TruncateError(msg string) string {
	runes := []rune(msg)
	if len(runes) <= models.MaxErrorLength {
		return msg
	}
	return string(runes[:models.MaxErrorLength])
}
