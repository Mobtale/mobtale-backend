package app

import (
	"context"

	"github.com/jackc/pgx/v5"

	noticemodels "github.com/Mobtale/mobtale-backend/internal/notices/models"
	noticeservices "github.com/Mobtale/mobtale-backend/internal/notices/services"
	payoutmodels "github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

// PayoutNotifications tells a publisher in its dashboard that a payout to it
// was recorded. The amount is left to the payouts page, which shows it.
type PayoutNotifications struct {
	Notices *noticeservices.Notices
}

func (n PayoutNotifications) PayoutRecorded(ctx context.Context, tx pgx.Tx, p payoutmodels.Payout) error {
	return n.Notices.Notify(ctx, tx, noticemodels.NewNotification{
		Owner:     noticemodels.Owner{Kind: noticemodels.OwnerPublisher, ID: p.PublisherID},
		Kind:      noticemodels.KindPayoutRecorded,
		Title:     "A payout was recorded",
		Body:      "Mobtale recorded a payout to you. Its amount and reference are under Earnings, Payouts.",
		Link:      "/publisher/earnings?tab=payouts",
		DedupeKey: noticemodels.KindPayoutRecorded + ":" + p.ID,
	}, p.CreatedAt)
}
