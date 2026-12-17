package posting

import (
	"strings"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

func Validate(idempotencyKey string, entries []models.Entry) error {
	if strings.TrimSpace(idempotencyKey) == "" {
		return models.ErrMissingIdempotencyKey
	}
	if len(entries) == 0 {
		return models.ErrNoEntries
	}
	var sum int64
	for _, e := range entries {
		if e.Amount == 0 {
			return models.ErrZeroAmount
		}
		sum += e.Amount
	}
	if sum != 0 {
		return models.ErrUnbalanced
	}
	return nil
}
