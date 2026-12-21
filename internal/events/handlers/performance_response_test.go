package handlers

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestPerformanceResponseShowsMoneyOnlyWhenAllowed(t *testing.T) {
	day := time.Date(2026, 12, 18, 0, 0, 0, 0, time.UTC)
	counts := models.PerformanceCounts{Served: 4, Impressions: 3, Starts: 2, Verified: 2, Rejected: 1, SpentPaise: 2001}
	report := models.PerformanceReport{
		Filter: models.SummaryFilter{From: day, To: day},
		Rows:   []models.DailyPerformance{{Day: day, PublisherID: "pub_1", AppID: "app_1", AppName: "Shoply", Environment: "live", CampaignID: "cmp_1", CampaignName: "Mango launch", Counts: counts}},
		Totals: counts, ShowMoney: true,
	}
	cases := []struct {
		name      string
		showMoney bool
		want      string
	}{
		{"brand", true, `{"from":"2026-12-18","to":"2026-12-18","totals":{"served":4,"impressions":3,"starts":2,"verified":2,"reversed":0,"rejected":1,"spentPaise":2001,"cpvePaise":1001},"rows":[{"day":"2026-12-18","publisherId":"pub_1","appId":"app_1","appName":"Shoply","environment":"live","campaignId":"cmp_1","campaignName":"Mango launch","served":4,"impressions":3,"starts":2,"verified":2,"reversed":0,"rejected":1,"spentPaise":2001,"cpvePaise":1001}]}`},
		{"publisher", false, `{"from":"2026-12-18","to":"2026-12-18","totals":{"served":4,"impressions":3,"starts":2,"verified":2,"reversed":0,"rejected":1},"rows":[{"day":"2026-12-18","publisherId":"pub_1","appId":"app_1","appName":"Shoply","environment":"live","campaignId":"cmp_1","campaignName":"Mango launch","served":4,"impressions":3,"starts":2,"verified":2,"reversed":0,"rejected":1}]}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			report.ShowMoney = c.showMoney
			got, err := json.Marshal(newPerformanceResponse(report))
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != c.want {
				t.Fatalf("got  %s\nwant %s", got, c.want)
			}
		})
	}
}
