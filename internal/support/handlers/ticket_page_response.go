package handlers

import "github.com/Mobtale/mobtale-backend/internal/support/models"

type ticketPageResponse struct {
	Items      []ticketResponse `json:"items"`
	NextCursor string           `json:"nextCursor,omitempty"`
}

func newTicketPageResponse(p models.TicketPage) ticketPageResponse {
	items := make([]ticketResponse, 0, len(p.Items))
	for _, t := range p.Items {
		items = append(items, newTicketResponse(t))
	}
	return ticketPageResponse{Items: items, NextCursor: p.NextCursor}
}
