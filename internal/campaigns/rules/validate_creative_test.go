package rules_test

import (
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
	"github.com/Mobtale/mobtale-backend/internal/campaigns/rules"
)

func validCreative() models.VideoCreative {
	return models.VideoCreative{
		DurationMs:   15000,
		ThumbnailURL: "https://cdn.example.com/thumb.jpg",
		Renditions: []models.VideoRendition{
			{HeightPx: 480, URL: "https://cdn.example.com/480.mp4"},
			{HeightPx: 720, URL: "https://cdn.example.com/720.mp4"},
		},
	}
}

func TestValidateCreative(t *testing.T) {
	if err := rules.ValidateCreative(validCreative()); err != nil {
		t.Fatal(err)
	}
	cases := map[string]func(*models.VideoCreative){
		"zero duration":       func(c *models.VideoCreative) { c.DurationMs = 0 },
		"http thumbnail":      func(c *models.VideoCreative) { c.ThumbnailURL = "http://cdn.example.com/t.jpg" },
		"relative thumbnail":  func(c *models.VideoCreative) { c.ThumbnailURL = "/t.jpg" },
		"thumbnail with user": func(c *models.VideoCreative) { c.ThumbnailURL = "https://a:b@cdn.example.com/t.jpg" },
		"no renditions":       func(c *models.VideoCreative) { c.Renditions = nil },
		"javascript url":      func(c *models.VideoCreative) { c.Renditions[0].URL = "javascript:alert(1)" },
		"same height twice":   func(c *models.VideoCreative) { c.Renditions[1].HeightPx = 480 },
		"zero height":         func(c *models.VideoCreative) { c.Renditions[0].HeightPx = 0 },
		"too many renditions": func(c *models.VideoCreative) {
			for h := 1; h <= 5; h++ {
				c.Renditions = append(c.Renditions, models.VideoRendition{HeightPx: 1000 + h, URL: "https://cdn.example.com/x.mp4"})
			}
		},
	}
	for name, change := range cases {
		c := validCreative()
		change(&c)
		wantErr(t, name, rules.ValidateCreative(c), models.ErrInvalidCreative)
	}
}
