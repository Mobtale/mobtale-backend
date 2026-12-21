package rules

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestEarningsByPlacementAddsUpEachPlacementHighestFirst(t *testing.T) {
	rows := []models.DailyEarnings{
		{AppID: "app_1", AppName: "Android", PlacementID: "plc_feed", PlacementName: "Feed", Counts: models.EarningsCounts{Verified: 1, EarnedPaise: 300}},
		{AppID: "app_1", AppName: "Android", PlacementID: "plc_rewards", PlacementName: "Rewards", Counts: models.EarningsCounts{Verified: 2, EarnedPaise: 500}},
		{AppID: "app_1", AppName: "Android", PlacementID: "plc_feed", PlacementName: "Feed", Counts: models.EarningsCounts{Verified: 1, Reversed: 1, EarnedPaise: 300, ReversedPaise: 300}},
	}
	got := EarningsByPlacement(rows)
	if len(got) != 2 {
		t.Fatalf("EarningsByPlacement() = %+v", got)
	}
	if got[0].PlacementID != "plc_feed" || got[0].Counts != (models.EarningsCounts{Verified: 2, Reversed: 1, EarnedPaise: 600, ReversedPaise: 300}) {
		t.Errorf("first = %+v, want the feed with 600 earned", got[0])
	}
	if got[1].PlacementID != "plc_rewards" || got[1].PlacementName != "Rewards" || got[1].Counts.EarnedPaise != 500 {
		t.Errorf("second = %+v", got[1])
	}
}
