package rules

import "github.com/Mobtale/mobtale-backend/internal/redemption/models"

// maxOrderTotalPaise is ₹10,000 crore, far above any real order, to catch a
// total sent in the wrong unit.
const maxOrderTotalPaise = 10_000_000_000_000

// CheckOrderTotal accepts no total, or a positive one up to the maximum.
func CheckOrderTotal(orderTotalPaise *int64) error {
	if orderTotalPaise == nil {
		return nil
	}
	if *orderTotalPaise < 1 || *orderTotalPaise > maxOrderTotalPaise {
		return models.ErrInvalidOrderTotal
	}
	return nil
}
