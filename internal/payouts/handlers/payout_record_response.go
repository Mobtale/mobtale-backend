package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/payouts/models"
)

type payoutRecordResponse struct {
	PayoutID    string    `json:"payoutId"`
	PayoutRef   string    `json:"payoutRef"`
	AmountPaise int64     `json:"amountPaise"`
	CreatedAt   time.Time `json:"createdAt"`
}

func newPayoutRecordResponse(p models.Payout) payoutRecordResponse {
	return payoutRecordResponse{PayoutID: p.ID, PayoutRef: p.PayoutRef, AmountPaise: p.AmountPaise, CreatedAt: p.CreatedAt.UTC()}
}
