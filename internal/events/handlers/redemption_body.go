package handlers

import (
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

type redemptionBody struct {
	RedemptionID    string     `json:"redemptionId"`
	OrderRef        string     `json:"orderRef"`
	Environment     string     `json:"environment"`
	AmountCredits   int64      `json:"amountCredits"`
	AmountPaise     int64      `json:"amountPaise"`
	OrderTotalPaise *int64     `json:"orderTotalPaise,omitempty"`
	Status          string     `json:"status"`
	CreatedAt       time.Time  `json:"createdAt"`
	DecidedAt       *time.Time `json:"decidedAt,omitempty"`
}

func newRedemptionBody(r models.PublisherRedemption) redemptionBody {
	return redemptionBody{
		RedemptionID: r.ID, OrderRef: r.OrderRef, Environment: r.Environment, AmountCredits: r.AmountCredits,
		AmountPaise: r.AmountPaise, OrderTotalPaise: r.OrderTotalPaise, Status: r.Status, CreatedAt: r.CreatedAt, DecidedAt: r.DecidedAt,
	}
}
