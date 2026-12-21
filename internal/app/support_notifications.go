package app

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	noticemodels "github.com/Mobtale/mobtale-backend/internal/notices/models"
	noticeservices "github.com/Mobtale/mobtale-backend/internal/notices/services"
	supportmodels "github.com/Mobtale/mobtale-backend/internal/support/models"
)

// SupportNotifications tells Mobtale's dashboard of a new ticket or a
// customer's reply, and the brand's or publisher's dashboard of Mobtale's
// reply, once for each message.
type SupportNotifications struct {
	Notices *noticeservices.Notices
}

func (n SupportNotifications) TicketChanged(ctx context.Context, tx pgx.Tx, c supportmodels.TicketChange) error {
	note := noticemodels.NewNotification{
		Owner:     noticemodels.Owner{Kind: noticemodels.OwnerMobtale},
		Kind:      noticemodels.KindSupportTicket,
		Title:     "Reply on a support ticket: " + c.Ticket.Subject,
		Body:      fmt.Sprintf("%s replied for their %s.", c.Message.AuthorName, c.Ticket.Owner.Kind),
		Link:      "/admin/support/" + c.Ticket.ID,
		DedupeKey: "support:" + c.Message.ID,
	}
	switch {
	case c.Message.FromMobtale:
		note.Owner = noticemodels.Owner{Kind: c.Ticket.Owner.Kind, ID: c.Ticket.Owner.ID}
		note.Kind = noticemodels.KindSupportReply
		note.Title = "Mobtale replied: " + c.Ticket.Subject
		note.Body = "Mobtale support answered your ticket."
		note.Link = "/" + c.Ticket.Owner.Kind + "/support/" + c.Ticket.ID
	case c.Opened:
		note.Title = "New support ticket: " + c.Ticket.Subject
		note.Body = fmt.Sprintf("%s opened a ticket about %s for their %s.", c.Message.AuthorName, c.Ticket.Topic, c.Ticket.Owner.Kind)
	}
	return n.Notices.Notify(ctx, tx, note, c.Message.CreatedAt)
}
