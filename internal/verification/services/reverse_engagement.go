package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
	"github.com/Mobtale/mobtale-backend/internal/verification/repository"
	"github.com/Mobtale/mobtale-backend/internal/verification/rules"
)

// ReverseEngagement takes back what a verified engagement paid and records
// why, in one transaction: the wallet posts the opposite of the payment and
// the engagement is marked reversed, or neither happens. Reversing an
// engagement already reversed returns that first reversal, whatever reason
// is given now.
func (v *Verification) ReverseEngagement(ctx context.Context, engagementID, reason string, now time.Time) (models.ReversedEngagement, error) {
	// Postgres keeps microseconds; answering with the stored time keeps a
	// retried reversal's answer the same as the first.
	now = now.UTC().Truncate(time.Microsecond)
	if !rules.IsReversalReason(reason) {
		return models.ReversedEngagement{}, models.ErrInvalidReversalReason
	}
	tx, err := v.pool.Begin(ctx)
	if err != nil {
		return models.ReversedEngagement{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	e, err := repository.LockEngagement(ctx, tx, engagementID)
	if err != nil {
		return models.ReversedEngagement{}, err
	}
	if e.ReversedAt != nil {
		return models.ReversedEngagement{EngagementID: e.ID, Reason: e.ReversalReason, CreditsReversed: e.CreditsEarned, ReversedAt: *e.ReversedAt}, nil
	}
	if e.Status != models.StatusVerified {
		return models.ReversedEngagement{}, models.ErrEngagementNotVerified
	}
	credits, err := v.wallet.Reverse(ctx, tx, models.Reversal{EngagementID: e.ID, PartnerUserID: e.PartnerUserID, Reason: reason})
	if errors.Is(err, models.ErrCreditsSpent) || errors.Is(err, models.ErrReversalNotCovered) {
		return models.ReversedEngagement{}, err
	}
	if err != nil {
		return models.ReversedEngagement{}, fmt.Errorf("reverse payment: %w", err)
	}
	if err := repository.MarkEngagementReversed(ctx, tx, e.ID, now, reason); err != nil {
		return models.ReversedEngagement{}, fmt.Errorf("mark engagement reversed: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return models.ReversedEngagement{}, fmt.Errorf("commit reversal: %w", err)
	}
	return models.ReversedEngagement{EngagementID: e.ID, Reason: reason, CreditsReversed: credits, ReversedAt: now}, nil
}
