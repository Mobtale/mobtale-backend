package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	verificationmodels "github.com/Mobtale/mobtale-backend/internal/verification/models"
	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// EngagementVerified writes engagement.verified and credits.issued.
func (n *WebhookNotices) EngagementVerified(ctx context.Context, tx pgx.Tx, v verificationmodels.VerifiedEngagement) error {
	ref, err := n.Sessions.PartnerUserRef(ctx, v.PartnerUserID)
	if err != nil {
		return fmt.Errorf("partner user ref: %w", err)
	}
	at := v.VerifiedAt.UTC().Format(time.RFC3339)
	events := []webhookmodels.NewEvent{
		{
			Type:      webhookmodels.EventEngagementVerified,
			DedupeKey: webhookmodels.EventEngagementVerified + ":" + v.EngagementID,
			Data: map[string]any{
				"engagementId": v.EngagementID, "campaignId": v.CampaignID, "appId": v.AppID,
				"partnerUserRef": ref, "creditsEarned": v.CreditsEarned, "verifiedAt": at,
			},
		},
		{
			Type:      webhookmodels.EventCreditsIssued,
			DedupeKey: webhookmodels.EventCreditsIssued + ":engagement:" + v.EngagementID,
			Data: map[string]any{
				"partnerUserRef": ref, "credits": v.CreditsEarned, "balanceCredits": v.BalanceCredits,
				"source": "engagement", "engagementId": v.EngagementID, "issuedAt": at,
			},
		},
	}
	for _, e := range events {
		e.PublisherID, e.Environment = v.PublisherID, v.Environment
		if err := n.Webhooks.Enqueue(ctx, tx, e, v.VerifiedAt); err != nil {
			return err
		}
	}
	return nil
}
