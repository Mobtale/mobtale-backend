package rules

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestTotalDeliveryAddsEveryRow(t *testing.T) {
	rows := []models.DailyDelivery{
		{Counts: models.DeliveryCounts{Requests: 10, Filled: 7, NoGigs: 2, DailyCapReached: 1, Served: 9}},
		{Counts: models.DeliveryCounts{Requests: 3, Filled: 1, Paused: 2, Served: 1}},
	}
	want := models.DeliveryCounts{Requests: 13, Filled: 8, NoGigs: 2, DailyCapReached: 1, Paused: 2, Served: 10}
	if got := TotalDelivery(rows); got != want {
		t.Fatalf("TotalDelivery() = %+v, want %+v", got, want)
	}
	if got := TotalDelivery(nil); got != (models.DeliveryCounts{}) {
		t.Fatalf("TotalDelivery(nil) = %+v, want zero", got)
	}
}
