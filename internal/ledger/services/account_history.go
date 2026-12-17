package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// AccountHistory pages through an account's entries, newest first. Pass the
// last EntryID of a page as beforeEntryID for the next one, or 0 to start.
func (l *Ledger) AccountHistory(ctx context.Context, accountID, beforeEntryID int64, limit int) ([]models.HistoryEntry, error) {
	entries, err := repository.FindAccountHistory(ctx, l.pool, accountID, beforeEntryID, limit)
	if err != nil {
		return nil, fmt.Errorf("account history: %w", err)
	}
	return entries, nil
}
