package services

import "github.com/Mobtale/mobtale-backend/internal/ledger/models"

func checkAccountsCanApply(locked map[int64]models.LockedAccount, netChange map[int64]int64) error {
	if len(locked) != len(netChange) {
		return models.ErrAccountNotFound
	}
	currency := ""
	for accountID, delta := range netChange {
		account := locked[accountID]
		if currency == "" {
			currency = account.Currency
		} else if account.Currency != currency {
			return models.ErrCurrencyMismatch
		}
		if !account.AllowNegative && account.Balance+delta < 0 {
			return models.ErrInsufficientFunds
		}
	}
	return nil
}
