package services

import (
	"context"

	ledgermodels "github.com/Mobtale/mobtale-backend/internal/ledger/models"
	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
	"github.com/Mobtale/mobtale-backend/internal/payouts/repository"
)

// Payable is what Mobtale owes a publisher now and has paid it so far.
func (s *Payouts) Payable(ctx context.Context, publisherID string) (models.Payable, error) {
	exists, paidOut, err := repository.SumPaidOut(ctx, s.pool, publisherID)
	if err != nil {
		return models.Payable{}, err
	}
	if !exists {
		return models.Payable{}, models.ErrPublisherNotFound
	}
	redeemed, err := s.balanceOf(ctx, ledgermodels.AccountRedeemedCredits, publisherID)
	if err != nil {
		return models.Payable{}, err
	}
	share, err := s.balanceOf(ctx, ledgermodels.AccountPublisherPayable, publisherID)
	if err != nil {
		return models.Payable{}, err
	}
	return models.Payable{
		PublisherID: publisherID, OwedPaise: redeemed + share, RedeemedPaise: redeemed,
		RevenueSharePaise: share, PaidOutPaise: paidOut,
	}, nil
}
