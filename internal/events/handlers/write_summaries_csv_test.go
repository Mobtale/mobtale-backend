package handlers

import (
	"bytes"
	"testing"
	"time"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestWriteSummariesCSV(t *testing.T) {
	day := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	var out bytes.Buffer
	err := writeSummariesCSV(&out, []models.DailySummary{
		{Day: day, PublisherID: "pub_1", AppID: "app_1", Environment: "live", Name: "sdk_initialized", Events: 3, Users: 2, Sessions: 2},
		{Day: day, PublisherID: "pub_1", AppID: "app_1", Environment: "live", CampaignID: "cmp_1", Name: "gig_impression", Events: 1, Users: 1, Sessions: 1},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "day,publisherId,appId,environment,campaignId,name,events,users,sessions\n" +
		"2026-12-17,pub_1,app_1,live,,sdk_initialized,3,2,2\n" +
		"2026-12-17,pub_1,app_1,live,cmp_1,gig_impression,1,1,1\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}

	out.Reset()
	if err := writeSummariesCSV(&out, nil); err != nil || out.String() != "day,publisherId,appId,environment,campaignId,name,events,users,sessions\n" {
		t.Errorf("no rows: got %q, %v; want the header alone", out.String(), err)
	}
}
