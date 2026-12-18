package repository

import (
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/Mobtale/mobtale-backend/internal/verification/models"
)

// engagementColumns is read in the order scanEngagement expects.
const engagementColumns = `
	id, delivery_id, campaign_id, partner_user_id, publisher_id, app_id, environment, device_id_hash,
	price_paise, reward_credits, status, started_at, start_token_expires_at, completed_at,
	coalesce(completion_key, ''), coalesce(answer_option_id, ''), coalesce(rejection_reason, ''),
	coalesce(credits_earned, 0), coalesce(balance_credits_after, 0), reversed_at, coalesce(reversal_reason, '')`

// scanEngagement reads one row of engagementColumns; no row is
// ErrEngagementNotFound.
func scanEngagement(row pgx.Row) (models.Engagement, error) {
	var e models.Engagement
	err := row.Scan(&e.ID, &e.DeliveryID, &e.CampaignID, &e.PartnerUserID, &e.PublisherID, &e.AppID, &e.Environment,
		&e.DeviceIDHash, &e.PricePaise, &e.RewardCredits, &e.Status, &e.StartedAt, &e.StartTokenExpiresAt, &e.CompletedAt,
		&e.CompletionKey, &e.AnswerOptionID, &e.RejectionReason, &e.CreditsEarned, &e.BalanceCreditsAfter, &e.ReversedAt, &e.ReversalReason)
	if errors.Is(err, pgx.ErrNoRows) {
		return models.Engagement{}, models.ErrEngagementNotFound
	}
	return e, err
}
