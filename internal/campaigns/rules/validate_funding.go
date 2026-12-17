package rules

import (
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const maxIdempotencyKeyRunes = 128

func ValidateFunding(amountPaise int64, idempotencyKey string) error {
	if amountPaise <= 0 || idempotencyKey == "" || utf8.RuneCountInString(idempotencyKey) > maxIdempotencyKeyRunes {
		return models.ErrInvalidFunding
	}
	return nil
}
