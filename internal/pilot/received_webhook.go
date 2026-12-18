package pilot

type ReceivedWebhook struct {
	EventID string         `json:"eventId"`
	Type    string         `json:"type"`
	Data    map[string]any `json:"data"`
}
