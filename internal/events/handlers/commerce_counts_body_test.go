package handlers

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestCommerceAveragesOnlyOrdersWithATotal(t *testing.T) {
	body := newCommerceCountsBody(models.CommerceCounts{Confirmed: 3, OrdersWithTotal: 2, OrderTotalPaise: 30001, RedeemedPaise: 1500, RedeemedOnTotalledPaise: 800})
	if body.AverageOrderPaise == nil || *body.AverageOrderPaise != 15001 {
		t.Fatalf("average %v, want 15001 (15000.5 rounded up)", body.AverageOrderPaise)
	}
	if body.CreditShareBasisPoints == nil || *body.CreditShareBasisPoints != 267 {
		t.Fatalf("share %v, want 267 (800 of 30001)", body.CreditShareBasisPoints)
	}
	empty := newCommerceCountsBody(models.CommerceCounts{Confirmed: 2, RedeemedPaise: 900})
	if empty.AverageOrderPaise != nil || empty.CreditShareBasisPoints != nil {
		t.Fatalf("no totals, but %+v", empty)
	}
}
