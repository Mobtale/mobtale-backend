package app

import (
	"context"
	"strconv"

	"github.com/jackc/pgx/v5"

	noticemodels "github.com/Mobtale/mobtale-backend/internal/notices/models"
	noticeservices "github.com/Mobtale/mobtale-backend/internal/notices/services"
	payoutprofilemodels "github.com/Mobtale/mobtale-backend/internal/payoutprofile/models"
)

// PayoutProfileNotifications tell a publisher's team and Mobtale that its
// payout details changed, naming who changed them and nothing of the details,
// so a change nobody meant is caught before money goes out.
type PayoutProfileNotifications struct {
	Notices *noticeservices.Notices
}

func (n PayoutProfileNotifications) ProfileChanged(ctx context.Context, tx pgx.Tx, c payoutprofilemodels.ChangeNotice) error {
	key := noticemodels.KindPayoutDetails + ":" + c.PublisherID + ":" + strconv.FormatInt(c.ChangedAt.UnixNano(), 10)
	err := n.Notices.Notify(ctx, tx, noticemodels.NewNotification{
		Owner:     noticemodels.Owner{Kind: noticemodels.OwnerPublisher, ID: c.PublisherID},
		Kind:      noticemodels.KindPayoutDetails,
		Title:     "Your payout details were changed",
		Body:      c.ChangedBy + " changed the bank and tax details Mobtale pays you with. If nobody on your team meant to, contact Mobtale support.",
		Link:      "/publisher/earnings?tab=profile",
		DedupeKey: key,
	}, c.ChangedAt)
	if err != nil {
		return err
	}
	return n.Notices.Notify(ctx, tx, noticemodels.NewNotification{
		Owner:     noticemodels.Owner{Kind: noticemodels.OwnerMobtale},
		Kind:      noticemodels.KindPayoutDetails,
		Title:     "A publisher changed its payout details",
		Body:      c.ChangedBy + " changed their publisher's bank and tax details. Check the change was meant before the next payout.",
		Link:      "/admin/publishers/" + c.PublisherID,
		DedupeKey: key + ":mobtale",
	}, c.ChangedAt)
}
