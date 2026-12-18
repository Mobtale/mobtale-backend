package rules

import ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"

// PaidTo is what a transaction's entries moved into one account; negative
// when they took from it.
func PaidTo(entries []ledgermodels.Entry, accountID int64) int64 {
	var paid int64
	for _, e := range entries {
		if e.AccountID == accountID {
			paid += e.Amount
		}
	}
	return paid
}
