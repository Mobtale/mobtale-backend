package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/ledger/repository"
)

// Every transaction sums to zero, and every cached balance equals the sum of its entries.
func (l *Ledger) CheckIntegrity(ctx context.Context) ([]models.IntegrityIssue, error) {
	unbalanced, err := repository.FindUnbalancedTransactions(ctx, l.pool)
	if err != nil {
		return nil, err
	}
	mismatches, err := repository.FindBalanceMismatches(ctx, l.pool)
	if err != nil {
		return nil, err
	}
	return append(unbalanced, mismatches...), nil
}
