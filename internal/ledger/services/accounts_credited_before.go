package services

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// AccountsCreditedBefore pages, by id after afterID, through INR accounts of
// one type that hold money and were credited before the given time.
func (l *Ledger) AccountsCreditedBefore(ctx context.Context, accountType string, before time.Time, afterID int64, limit int) ([]models.Account, error) {
	return repository.FindAccountsCreditedBefore(ctx, l.pool, accountType, models.DefaultCurrency, before, afterID, limit)
}
