package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/redemption/models"
)

type redemptionResponse struct {
	RedemptionID    string    `json:"redemptionId"`
	OrderRef        string    `json:"orderRef"`
	Status          string    `json:"status"`
	AmountCredits   int64     `json:"amountCredits"`
	AmountPaise     int64     `json:"amountPaise"`
	CreatedAt       time.Time `json:"createdAt"`
	ExpiresAt       time.Time `json:"expiresAt"`
	OrderTotalPaise *int64    `json:"orderTotalPaise,omitempty"`
}

func newRedemptionResponse(r models.Redemption) redemptionResponse {
	return redemptionResponse{
		RedemptionID: r.ID, OrderRef: r.OrderRef, Status: r.Status, AmountCredits: r.AmountCredits,
		AmountPaise: r.AmountPaise, CreatedAt: r.CreatedAt.UTC(), ExpiresAt: r.ExpiresAt.UTC(),
		OrderTotalPaise: r.OrderTotalPaise,
	}
}
