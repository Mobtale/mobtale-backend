package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestScopeSummaryFilter(t *testing.T) {
	asked := models.SummaryFilter{BrandID: "brd_other", PublisherID: "pub_other", AppID: "app_1", CampaignID: "cmp_1"}
	tests := []struct {
		name   string
		viewer models.Viewer
		want   models.SummaryFilter
	}{
		{"a super admin keeps what it asked for", models.Viewer{}, asked},
		{"a brand sees only its own campaigns", models.Viewer{BrandID: "brd_mine"},
			models.SummaryFilter{BrandID: "brd_mine", PublisherID: "pub_other", AppID: "app_1", CampaignID: "cmp_1"}},
		{"a publisher sees only its own apps", models.Viewer{PublisherID: "pub_mine"},
			models.SummaryFilter{BrandID: "brd_other", PublisherID: "pub_mine", AppID: "app_1", CampaignID: "cmp_1"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rules.ScopeSummaryFilter(asked, tt.viewer); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
