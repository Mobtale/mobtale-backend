package rules

import (
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

func ValidatePayout(payoutRef string, amountPaise int64) error {
	if amountPaise <= 0 {
		return models.ErrInvalidAmount
	}
	if n := utf8.RuneCountInString(payoutRef); n == 0 || n > models.MaxPayoutRefLength {
		return models.ErrInvalidPayoutRef
	}
	return nil
}
