package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/support/models"
)

type ticketResponse struct {
	TicketID  string    `json:"ticketId"`
	OwnerKind string    `json:"ownerKind"`
	OwnerID   string    `json:"ownerId"`
	Subject   string    `json:"subject"`
	Topic     string    `json:"topic"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func newTicketResponse(t models.Ticket) ticketResponse {
	return ticketResponse{
		TicketID: t.ID, OwnerKind: t.Owner.Kind, OwnerID: t.Owner.ID, Subject: t.Subject, Topic: t.Topic,
		Status: t.Status, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
}
