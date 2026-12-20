package services

import (
	"context"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/repository"
)

// RefundEndedCampaigns refunds up to batch ended campaigns that kept budget
// back for gigs in progress, once none of those gigs can still be completed.
// It returns how many it refunded; campaigns still holding budget wait for a
// later run.
func (s *Campaigns) RefundEndedCampaigns(ctx context.Context, batch int) (int, error) {
	ids, err := repository.FindUnrefundedEndedCampaignIDs(ctx, s.pool, batch)
	if err != nil {
		return 0, err
	}
	refunded := 0
	for _, id := range ids {
		done, err := s.refundHeldBack(ctx, id)
		if err != nil {
			return refunded, err
		}
		if done {
			refunded++
		}
	}
	return refunded, nil
}
