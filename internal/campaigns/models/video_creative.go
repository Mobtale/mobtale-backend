package models

// Stored as JSONB in campaigns.creative; the json tags are the stored shape.
type VideoCreative struct {
	DurationMs   int              `json:"durationMs"`
	ThumbnailURL string           `json:"thumbnailUrl"`
	Renditions   []VideoRendition `json:"renditions"`
}
