package services

import (
	"context"
	"errors"

	"github.com/Mobtale/mobtale-backend/internal/credits/models"
	"github.com/Mobtale/mobtale-backend/internal/credits/rules"
	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// Transactions pages through a user's wallet history, newest first.
func (c *Credits) Transactions(ctx context.Context, partnerUserID, cursor string, limit int) (models.TransactionPage, error) {
	before, err := rules.DecodeCursor(cursor)
	if err != nil {
		return models.TransactionPage{}, err
	}
	size, err := rules.PageSize(limit, c.settings)
	if err != nil {
		return models.TransactionPage{}, err
	}
	wallet, err := c.ledger.FindAccount(ctx, ledgermodels.AccountUserCredits, partnerUserID)
	if errors.Is(err, ledgermodels.ErrAccountNotFound) {
		return models.TransactionPage{Items: []models.Transaction{}}, nil
	}
	if err != nil {
		return models.TransactionPage{}, err
	}
	// One extra entry tells whether there is a next page.
	entries, err := c.ledger.AccountHistory(ctx, wallet.ID, before, size+1)
	if err != nil {
		return models.TransactionPage{}, err
	}
	page := models.TransactionPage{Items: []models.Transaction{}}
	if len(entries) > size {
		entries = entries[:size]
		page.NextCursor = rules.EncodeCursor(entries[size-1].EntryID)
	}
	for _, e := range entries {
		if tx, ok := rules.TransactionOf(e, c.settings.CreditValuePaise); ok {
			page.Items = append(page.Items, tx)
		}
	}
	return page, nil
}
