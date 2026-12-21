package rules

import "github.com/Mobtale/mobtale-backend/internal/events/models"

// CheckTransactionFilter accepts an empty status or one of known, and an
// empty environment or sandbox or live.
func CheckTransactionFilter(f models.TransactionFilter, known []string) error {
	if f.Limit < 0 || (f.Environment != "" && f.Environment != "sandbox" && f.Environment != "live") {
		return models.ErrInvalidTransactionFilter
	}
	if f.Status == "" {
		return nil
	}
	for _, status := range known {
		if f.Status == status {
			return nil
		}
	}
	return models.ErrInvalidTransactionFilter
}
