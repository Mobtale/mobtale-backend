package app

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	redemptionmodels "github.com/Mobtale/mobtale-backend/internal/redemption/models"
	webhookmodels "github.com/Mobtale/mobtale-backend/internal/webhooks/models"
)

// CreditsRedeemed writes credits.redeemed.
func (n *WebhookNotices) CreditsRedeemed(ctx context.Context, tx pgx.Tx, r redemptionmodels.Redemption, confirmedAt time.Time) error {
	ref, err := n.Sessions.PartnerUserRef(ctx, r.PartnerUserID)
	if err != nil {
		return fmt.Errorf("partner user ref: %w", err)
	}
	return n.Webhooks.Enqueue(ctx, tx, webhookmodels.NewEvent{
		PublisherID: r.PublisherID,
		Environment: r.Environment,
		Type:        webhookmodels.EventCreditsRedeemed,
		DedupeKey:   webhookmodels.EventCreditsRedeemed + ":" + r.ID,
		Data: map[string]any{
			"redemptionId": r.ID, "orderRef": r.OrderRef, "partnerUserRef": ref,
			"credits": r.AmountCredits, "confirmedAt": confirmedAt.UTC().Format(time.RFC3339),
		},
	}, confirmedAt)
}
