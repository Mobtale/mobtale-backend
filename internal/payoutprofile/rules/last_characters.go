package rules

import "github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"

func LastCharacters(s string) string {
	if len(s) <= models.LastCharacters {
		return s
	}
	return s[len(s)-models.LastCharacters:]
}
