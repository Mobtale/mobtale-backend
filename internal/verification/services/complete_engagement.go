package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
	"github.com/Mobtale/mobtale-backend/internal/verification/repository"
	"github.com/Mobtale/mobtale-backend/internal/verification/rules"
)

// CompleteEngagement decides a completion and, when it passes, pays it, all
// in one transaction: the delivery is marked completed within the user's
// daily caps, the wallet is paid once, the engagement is marked verified and
// the partner's webhooks are written, or none of it happens. A retry with
// the same idempotency key gets the original result. A completion that fails
// a check is rejected for good: RejectedError, which callers see only as
// ErrFraudDetected.
func (v *Verification) CompleteEngagement(ctx context.Context, req models.CompleteRequest, r models.Requester, now time.Time) (models.Completion, error) {
	if err := rules.ValidateCompleteRequest(req); err != nil {
		return models.Completion{}, err
	}
	tx, err := v.pool.Begin(ctx)
	if err != nil {
		return models.Completion{}, err
	}
	defer tx.Rollback(ctx) //nolint:errcheck

	e, err := repository.LockEngagement(ctx, tx, req.EngagementID)
	if err != nil {
		return models.Completion{}, err
	}
	if !rules.IsEngagementOf(e, r) {
		return models.Completion{}, models.ErrEngagementNotFound
	}
	if e.Status != models.StatusStarted {
		return v.decided(e, req)
	}
	if !rules.IsStartTokenFor(v.settings.SigningKey, req.StartToken, e, now) {
		return models.Completion{}, models.ErrStartTokenInvalid
	}
	terms, err := v.campaigns.CampaignTerms(ctx, e.CampaignID)
	if err != nil {
		return models.Completion{}, fmt.Errorf("campaign terms: %w", err)
	}
	if !rules.IsPollOption(req.AnswerOptionID, terms.PollOptionIDs) {
		return models.Completion{}, models.ErrInvalidAnswer
	}
	if reason := rules.RejectionReason(e, rules.HashDeviceID(r.DeviceID), terms, v.settings, now); reason != "" {
		return models.Completion{}, v.reject(ctx, tx, e, req, reason, now)
	}
	completion, err := v.pay(ctx, tx, e, terms, now)
	if err != nil {
		return models.Completion{}, err
	}
	if err := repository.MarkEngagementVerified(ctx, tx, e.ID, now, req.IdempotencyKey, req.AnswerOptionID, completion.CreditsEarned, completion.BalanceCredits); err != nil {
		return models.Completion{}, fmt.Errorf("mark engagement verified: %w", err)
	}
	if v.notifier != nil {
		err := v.notifier.EngagementVerified(ctx, tx, models.VerifiedEngagement{
			EngagementID: e.ID, CampaignID: e.CampaignID, PartnerUserID: e.PartnerUserID, PublisherID: e.PublisherID,
			AppID: e.AppID, Environment: e.Environment, CreditsEarned: completion.CreditsEarned,
			BalanceCredits: completion.BalanceCredits, VerifiedAt: now,
		})
		if err != nil {
			return models.Completion{}, fmt.Errorf("report verified engagement: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return models.Completion{}, fmt.Errorf("commit completion: %w", err)
	}
	return completion, nil
}

// decided answers a completion of an engagement already decided. A start
// token that was never this engagement's gets nothing back.
func (v *Verification) decided(e models.Engagement, req models.CompleteRequest) (models.Completion, error) {
	if !rules.IsSignedStartToken(v.settings.SigningKey, req.StartToken, e) {
		return models.Completion{}, models.ErrStartTokenInvalid
	}
	if e.Status == models.StatusRejected {
		return models.Completion{}, models.RejectedError{EngagementID: e.ID, Reason: e.RejectionReason}
	}
	if req.IdempotencyKey != e.CompletionKey {
		return models.Completion{}, models.ErrIdempotencyConflict
	}
	return models.Completion{EngagementID: e.ID, CreditsEarned: e.CreditsEarned, BalanceCredits: e.BalanceCreditsAfter}, nil
}

func (v *Verification) reject(ctx context.Context, tx pgx.Tx, e models.Engagement, req models.CompleteRequest, reason string, now time.Time) error {
	if err := repository.MarkEngagementRejected(ctx, tx, e.ID, now, req.IdempotencyKey, req.AnswerOptionID, reason); err != nil {
		return fmt.Errorf("mark engagement rejected: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit rejection: %w", err)
	}
	return models.RejectedError{EngagementID: e.ID, Reason: reason}
}

func (v *Verification) pay(ctx context.Context, tx pgx.Tx, e models.Engagement, terms models.CampaignTerms, now time.Time) (models.Completion, error) {
	err := v.deliveries.CompleteDelivery(ctx, tx, models.Delivery{
		ID: e.DeliveryID, CampaignID: e.CampaignID, PartnerUserID: e.PartnerUserID, PublisherID: e.PublisherID,
		AppID: e.AppID, Environment: e.Environment, PricePaise: e.PricePaise, RewardCredits: e.RewardCredits,
	}, now)
	if err != nil {
		return models.Completion{}, err
	}
	paid, err := v.wallet.Pay(ctx, tx, models.Payment{
		EngagementID: e.ID, CampaignID: e.CampaignID, BrandName: terms.BrandName, BudgetAccountID: terms.BudgetAccountID,
		PartnerUserID: e.PartnerUserID, PublisherID: e.PublisherID, Environment: e.Environment,
		PricePaise: e.PricePaise, RewardCredits: e.RewardCredits,
	})
	if errors.Is(err, models.ErrBudgetExhausted) {
		return models.Completion{}, err
	}
	if err != nil {
		return models.Completion{}, fmt.Errorf("pay engagement: %w", err)
	}
	return models.Completion{EngagementID: e.ID, CreditsEarned: paid.CreditsEarned, BalanceCredits: paid.AvailableCredits}, nil
}
