package posting

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

func NetChangeByAccount(entries []models.Entry) map[int64]int64 {
	net := map[int64]int64{}
	for _, e := range entries {
		net[e.AccountID] += e.Amount
	}
	return net
}
