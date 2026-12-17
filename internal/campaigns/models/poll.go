package models

// Stored as JSONB in campaigns.poll; the json tags are the stored shape.
type Poll struct {
	Question         string       `json:"question"`
	Options          []PollOption `json:"options"`
	TimeLimitSeconds *int         `json:"timeLimitSeconds,omitempty"`
}
