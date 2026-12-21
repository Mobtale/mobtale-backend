package handlers

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestEarningsResponseShowsRatesOnlyWhenThereIsSomethingToDivideBy(t *testing.T) {
	day := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	report := models.EarningsReport{
		Filter: models.SummaryFilter{From: day, To: day},
		Totals: models.EarningsCounts{Verified: 3, EarnedPaise: 1000}, Impressions: 3000,
	}
	got, err := json.Marshal(newEarningsResponse(report))
	if err != nil {
		t.Fatal(err)
	}
	want := `{"from":"2026-12-21","to":"2026-12-21","totals":{"verified":3,"reversed":0,"earnedPaise":1000,"reversedPaise":0,"earnedPerVerifiedPaise":333},"impressions":3000,"earnedPerThousandImpressionsPaise":333,"days":[],"placements":[],"rows":[]}`
	if string(got) != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}

	empty, err := json.Marshal(newEarningsResponse(models.EarningsReport{Filter: report.Filter}))
	if err != nil {
		t.Fatal(err)
	}
	wantEmpty := `{"from":"2026-12-21","to":"2026-12-21","totals":{"verified":0,"reversed":0,"earnedPaise":0,"reversedPaise":0},"impressions":0,"days":[],"placements":[],"rows":[]}`
	if string(empty) != wantEmpty {
		t.Fatalf("got  %s\nwant %s", empty, wantEmpty)
	}
}
