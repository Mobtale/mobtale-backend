package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/decisioning/models"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/repository"
	"github.com/Mobtale/mobtale-backend/internal/decisioning/rules"
)

// CompleteDelivery marks d completed at now inside the caller's transaction,
// which then spends the campaign's budget. It takes the user's lock and the
// campaign's budget lock, in the order Decide does, and checks the user's
// daily caps again: two deliveries offered at once could otherwise both be
// completed past a cap. At a cap it is ErrDailyCapReached; a delivery
// completed already is ErrDeliveryCompleted.
func (s *Decisioning) CompleteDelivery(ctx context.Context, tx pgx.Tx, d models.Delivery, now time.Time) error {
	if err := repository.LockPartnerUser(ctx, tx, d.PartnerUserID); err != nil {
		return fmt.Errorf("lock user: %w", err)
	}
	if err := repository.LockCampaignBudget(ctx, tx, d.CampaignID); err != nil {
		return fmt.Errorf("lock campaign budget: %w", err)
	}
	dayStart, _ := rules.DayBounds(now, s.settings.DayLocation)
	completed, err := repository.CountCompletionsSince(ctx, tx, d.PartnerUserID, dayStart)
	if err != nil {
		return fmt.Errorf("count today's completions: %w", err)
	}
	byCampaign, err := repository.CompletionsByCampaignSince(ctx, tx, d.PartnerUserID, dayStart)
	if err != nil {
		return fmt.Errorf("count today's completions by campaign: %w", err)
	}
	if rules.HasReachedCap(completed, s.settings.UserDailyCompletionCap) ||
		rules.HasReachedCap(byCampaign[d.CampaignID], s.settings.UserCampaignDailyCompletionCap) {
		return models.ErrDailyCapReached
	}
	marked, err := repository.MarkDeliveryCompleted(ctx, tx, d.ID, now)
	if err != nil {
		return fmt.Errorf("mark delivery completed: %w", err)
	}
	if !marked {
		return models.ErrDeliveryCompleted
	}
	return nil
}
