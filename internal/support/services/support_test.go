package services_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

func TestATicketGoesBackAndForthBetweenAPublisherAndMobtale(t *testing.T) {
	support, notifier := newTestSupport(t)
	ctx := context.Background()
	owner := models.Owner{Kind: models.OwnerPublisher, ID: uniqueID("pub_tkt_")}
	priya := models.Caller{UserID: "dsh_priya", Name: "Priya", Owner: owner}
	stranger := models.Caller{UserID: "dsh_x", Name: "X", Owner: models.Owner{Kind: models.OwnerPublisher, ID: uniqueID("pub_tkt_")}}
	mobtale := models.Caller{UserID: "dsh_ops", Name: "Mobtale support", Mobtale: true}
	start := time.Now()

	opened, err := support.OpenTicket(ctx, priya, models.NewTicket{Subject: " No gigs on iOS ", Topic: models.TopicIntegration, Body: "Ad requests return nothing."}, start)
	if err != nil || opened.Ticket.Status != models.StatusOpen || opened.Ticket.Subject != "No gigs on iOS" || len(opened.Messages) != 1 {
		t.Fatalf("open: %+v, %v", opened, err)
	}
	id := opened.Ticket.ID
	if len(notifier.changes) != 1 || !notifier.changes[0].Opened {
		t.Fatalf("Mobtale was not told of the new ticket: %+v", notifier.changes)
	}

	answered, err := support.Reply(ctx, mobtale, id, "Your placement was paused; resume it.", start.Add(time.Minute))
	if err != nil || answered.Ticket.Status != models.StatusAnswered || len(answered.Messages) != 2 || !answered.Messages[1].FromMobtale {
		t.Fatalf("Mobtale's reply: %+v, %v", answered, err)
	}
	if len(notifier.changes) != 2 || !notifier.changes[1].Message.FromMobtale {
		t.Fatalf("the publisher was not told of the reply: %+v", notifier.changes)
	}
	if closed, err := support.CloseTicket(ctx, priya, id, start.Add(2*time.Minute)); err != nil || closed.Status != models.StatusClosed {
		t.Fatalf("close: %+v, %v", closed, err)
	}
	reopened, err := support.Reply(ctx, priya, id, "It happened again.", start.Add(3*time.Minute))
	if err != nil || reopened.Ticket.Status != models.StatusOpen {
		t.Fatalf("a reply after closing: %+v, %v", reopened, err)
	}

	mine, err := support.Tickets(ctx, priya, models.TicketFilter{})
	if err != nil || len(mine.Items) != 1 || mine.Items[0].ID != id {
		t.Fatalf("the publisher's tickets: %+v, %v", mine, err)
	}
	if open, _ := support.Tickets(ctx, priya, models.TicketFilter{Status: models.StatusClosed}); len(open.Items) != 0 {
		t.Fatalf("closed filter: %+v", open)
	}
	if theirs, _ := support.Tickets(ctx, stranger, models.TicketFilter{}); len(theirs.Items) != 0 {
		t.Fatalf("a stranger lists %+v", theirs)
	}
	if _, err := support.Conversation(ctx, stranger, id); !errors.Is(err, models.ErrTicketNotFound) {
		t.Fatalf("a stranger reads: %v", err)
	}
	if _, err := support.Reply(ctx, stranger, id, "hi", start); !errors.Is(err, models.ErrTicketNotFound) {
		t.Fatalf("a stranger replies: %v", err)
	}
	if _, err := support.CloseTicket(ctx, stranger, id, start); !errors.Is(err, models.ErrTicketNotFound) {
		t.Fatalf("a stranger closes: %v", err)
	}
	read, err := support.Conversation(ctx, mobtale, id)
	if err != nil || len(read.Messages) != 3 || read.Messages[0].AuthorName != "Priya" {
		t.Fatalf("Mobtale reads: %+v, %v", read, err)
	}
	if _, err := support.OpenTicket(ctx, mobtale, models.NewTicket{Subject: "s", Topic: "other", Body: "b"}, start); !errors.Is(err, models.ErrMobtaleOpens) {
		t.Fatalf("Mobtale opens a ticket: %v", err)
	}
	if _, err := support.Tickets(ctx, priya, models.TicketFilter{Status: "pending"}); !errors.Is(err, models.ErrInvalidStatus) {
		t.Fatalf("bad status: %v", err)
	}
	if _, err := support.Reply(ctx, priya, id, "   ", start); !errors.Is(err, models.ErrInvalidMessage) {
		t.Fatalf("empty reply: %v", err)
	}
}

func TestTicketsPageForMobtale(t *testing.T) {
	support, _ := newTestSupport(t)
	ctx := context.Background()
	caller := models.Caller{UserID: "dsh_b", Name: "Brand", Owner: models.Owner{Kind: models.OwnerBrand, ID: uniqueID("brd_tkt_")}}
	at := time.Now()
	for i := range 3 {
		if _, err := support.OpenTicket(ctx, caller, models.NewTicket{Subject: "s", Topic: models.TopicCampaigns, Body: "b"}, at.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatal(err)
		}
	}
	first, err := support.Tickets(ctx, caller, models.TicketFilter{})
	if err != nil || len(first.Items) != 2 || first.NextCursor == "" {
		t.Fatalf("first page: %+v, %v", first, err)
	}
	second, err := support.Tickets(ctx, caller, models.TicketFilter{Cursor: first.NextCursor})
	if err != nil || len(second.Items) != 1 || second.NextCursor != "" {
		t.Fatalf("second page: %+v, %v", second, err)
	}
	if all, err := support.Tickets(ctx, models.Caller{Mobtale: true}, models.TicketFilter{Limit: 3}); err != nil || len(all.Items) != 3 {
		t.Fatalf("Mobtale's page: %+v, %v", all, err)
	}
}
