package rules

import (
	"math"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

// AmountPaise prices credits at today's credit value. An amount too large to
// price is ErrInvalidAmount rather than an overflow.
func AmountPaise(amountCredits, creditValuePaise int64) (int64, error) {
	if amountCredits < 1 || creditValuePaise < 1 || amountCredits > math.MaxInt64/creditValuePaise {
		return 0, models.ErrInvalidAmount
	}
	return amountCredits * creditValuePaise, nil
}
