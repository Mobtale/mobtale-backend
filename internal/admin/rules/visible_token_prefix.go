package rules

import "github.com/Mobtale/mobtale-backend/internal/admin/models"

const visibleTokenRandomChars = 6

func VisibleTokenPrefix(token string) string {
	visible := len(models.TokenPrefix) + visibleTokenRandomChars
	if len(token) < visible {
		return token
	}
	return token[:visible]
}
