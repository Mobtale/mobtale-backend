package rules

import (
	"net/url"

	"github.com/Mobtale/mobtale-backend/internal/campaigns/models"
)

const maxRenditions = 5

func ValidateCreative(creative models.VideoCreative) error {
	if creative.DurationMs <= 0 || !isHTTPSURL(creative.ThumbnailURL) {
		return models.ErrInvalidCreative
	}
	if len(creative.Renditions) == 0 || len(creative.Renditions) > maxRenditions {
		return models.ErrInvalidCreative
	}
	heights := make(map[int]bool, len(creative.Renditions))
	for _, rendition := range creative.Renditions {
		if rendition.HeightPx <= 0 || heights[rendition.HeightPx] || !isHTTPSURL(rendition.URL) {
			return models.ErrInvalidCreative
		}
		heights[rendition.HeightPx] = true
	}
	return nil
}

// The SDK loads these in a WebView, so only absolute https URLs are allowed.
func isHTTPSURL(raw string) bool {
	parsed, err := url.Parse(raw)
	return err == nil && parsed.Scheme == "https" && parsed.Host != "" && parsed.User == nil
}
