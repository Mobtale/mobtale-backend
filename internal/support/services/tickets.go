package services

import (
	"context"
	"fmt"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
	"github.com/Mobtale/mobtale-backend/internal/support/repository"
	"github.com/Mobtale/mobtale-backend/internal/support/rules"
)

// Tickets is one page of the tickets the caller can see, most recently
// changed first: their own brand's or publisher's, or every one for Mobtale.
func (s *Support) Tickets(ctx context.Context, caller models.Caller, f models.TicketFilter) (models.TicketPage, error) {
	if f.Status != "" && !rules.IsStatus(f.Status) {
		return models.TicketPage{}, models.ErrInvalidStatus
	}
	if !caller.Mobtale && caller.Owner.ID == "" {
		return models.TicketPage{Items: []models.Ticket{}}, nil
	}
	after, err := rules.DecodeCursor(f.Cursor)
	if err != nil {
		return models.TicketPage{}, err
	}
	owner := caller.Owner
	if caller.Mobtale {
		owner = models.Owner{}
	}
	size := rules.PageSize(f.Limit, s.settings.PageSizeDefault, s.settings.PageSizeMax)
	tickets, err := repository.ListTickets(ctx, s.pool, owner, f.Status, after, size+1)
	if err != nil {
		return models.TicketPage{}, fmt.Errorf("list tickets: %w", err)
	}
	page := models.TicketPage{Items: tickets}
	if len(tickets) > size {
		page.Items = tickets[:size]
		last := page.Items[size-1]
		page.NextCursor = rules.EncodeCursor(models.PageCursor{UpdatedAt: last.UpdatedAt, ID: last.ID})
	}
	return page, nil
}
