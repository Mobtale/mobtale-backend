package rules

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

func TestShowsMoney(t *testing.T) {
	cases := []struct {
		name   string
		viewer models.Viewer
		want   bool
	}{
		{"super admin", models.Viewer{}, true},
		{"brand", models.Viewer{BrandID: "brd_1"}, true},
		{"publisher", models.Viewer{PublisherID: "pub_1"}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ShowsMoney(c.viewer); got != c.want {
				t.Fatalf("ShowsMoney() = %v, want %v", got, c.want)
			}
		})
	}
}
