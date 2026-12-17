package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

func Reverse(original []models.Entry) []models.Entry {
	reversed := make([]models.Entry, len(original))
	for i, e := range original {
		reversed[i] = models.Entry{AccountID: e.AccountID, Amount: -e.Amount}
	}
	return reversed
}
