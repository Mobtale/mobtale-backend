package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

type payoutResponse struct {
	PayoutID    string    `json:"payoutId"`
	PublisherID string    `json:"publisherId"`
	PayoutRef   string    `json:"payoutRef"`
	AmountPaise int64     `json:"amountPaise"`
	CreatedAt   time.Time `json:"createdAt"`
	OwedPaise   int64     `json:"owedPaise"`
}

func newPayoutResponse(p models.Payout) payoutResponse {
	return payoutResponse{
		PayoutID: p.ID, PublisherID: p.PublisherID, PayoutRef: p.PayoutRef, AmountPaise: p.AmountPaise,
		CreatedAt: p.CreatedAt.UTC(), OwedPaise: p.OwedPaise,
	}
}
