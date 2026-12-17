package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

func sumOf(entries []models.Entry) int64 {
	var sum int64
	for _, e := range entries {
		sum += e.Amount
	}
	return sum
}
