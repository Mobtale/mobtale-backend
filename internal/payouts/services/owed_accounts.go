package services

import (
	"context"

	"github.com/jackc/pgx/v5"

	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
)

// owedAccounts are the two accounts that hold what Mobtale owes a publisher:
// what its users redeemed with it, and its share of engagement prices.
type owedAccounts struct {
	redeemed, payable ledgermodels.Account
}

func (s *Payouts) owedAccountsInTx(ctx context.Context, tx pgx.Tx, publisherID string) (owedAccounts, error) {
	redeemed, err := s.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountRedeemedCredits, publisherID, false)
	if err != nil {
		return owedAccounts{}, err
	}
	payable, err := s.ledger.EnsureAccountInTx(ctx, tx, ledgermodels.AccountPublisherPayable, publisherID, false)
	if err != nil {
		return owedAccounts{}, err
	}
	return owedAccounts{redeemed: redeemed, payable: payable}, nil
}
