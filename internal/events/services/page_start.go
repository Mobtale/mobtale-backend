package services

import (
	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

// pageStart checks f against the statuses its list knows and reads where
// the page starts, nil for the first page.
func pageStart(f models.TransactionFilter, known []string) (*models.PageCursor, error) {
	if err := rules.CheckTransactionFilter(f, known); err != nil {
		return nil, err
	}
	if f.Cursor == "" {
		return nil, nil
	}
	cursor, err := rules.DecodeCursor(f.Cursor)
	if err != nil {
		return nil, err
	}
	return &cursor, nil
}
