package handlers

import (
	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

type commerceCountsBody struct {
	ConfirmedRedemptions int64 `json:"confirmedRedemptions"`
	OrdersWithTotal      int64 `json:"ordersWithTotal"`
	OrderTotalPaise      int64 `json:"orderTotalPaise"`
	RedeemedPaise        int64 `json:"redeemedPaise"`
	// Absent when no order came with a total.
	AverageOrderPaise *int64 `json:"averageOrderPaise,omitempty"`
	// Share of the totalled orders' value paid with credits, in basis points.
	CreditShareBasisPoints *int64 `json:"creditShareBasisPoints,omitempty"`
}

const basisPointsPerWhole = 10000

func newCommerceCountsBody(c models.CommerceCounts) commerceCountsBody {
	body := commerceCountsBody{
		ConfirmedRedemptions: c.Confirmed, OrdersWithTotal: c.OrdersWithTotal,
		OrderTotalPaise: c.OrderTotalPaise, RedeemedPaise: c.RedeemedPaise,
	}
	if average, ok := rules.PerUnitPaise(c.OrderTotalPaise, c.OrdersWithTotal, 1); ok {
		body.AverageOrderPaise = &average
	}
	if share, ok := rules.PerUnitPaise(c.RedeemedOnTotalledPaise*basisPointsPerWhole, c.OrderTotalPaise, 1); ok {
		body.CreditShareBasisPoints = &share
	}
	return body
}
