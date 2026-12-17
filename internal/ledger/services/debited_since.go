package services

import (
	"context"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// DebitedSince is how much left an account since a time, as a positive number,
// leaving out transactions of exceptKinds (a campaign's refund, for example).
func (l *Ledger) DebitedSince(ctx context.Context, accountID int64, since time.Time, exceptKinds ...string) (int64, error) {
	return repository.SumDebitsSince(ctx, l.pool, accountID, since, exceptKinds)
}
