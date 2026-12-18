package rules

import (
	"encoding/json"
	"time"
)

type eventBody struct {
	EventID   string         `json:"eventId"`
	Type      string         `json:"type"`
	CreatedAt string         `json:"createdAt"`
	Data      map[string]any `json:"data"`
}

// EventBody is the WebhookEvent body of api/openapi.yaml.
func EventBody(eventID, eventType string, createdAt time.Time, data map[string]any) ([]byte, error) {
	if data == nil {
		data = map[string]any{}
	}
	return json.Marshal(eventBody{EventID: eventID, Type: eventType, CreatedAt: createdAt.UTC().Format(time.RFC3339), Data: data})
}
