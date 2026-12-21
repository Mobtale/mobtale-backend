package rules

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestAddCommerceCountsAddsEveryField(t *testing.T) {
	got := AddCommerceCounts([]models.DayCommerce{
		{Counts: models.CommerceCounts{Confirmed: 1, OrdersWithTotal: 1, OrderTotalPaise: 100, RedeemedPaise: 10, RedeemedOnTotalledPaise: 10}},
		{Counts: models.CommerceCounts{Confirmed: 2, OrdersWithTotal: 0, OrderTotalPaise: 0, RedeemedPaise: 30, RedeemedOnTotalledPaise: 0}},
	})
	want := models.CommerceCounts{Confirmed: 3, OrdersWithTotal: 1, OrderTotalPaise: 100, RedeemedPaise: 40, RedeemedOnTotalledPaise: 10}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
