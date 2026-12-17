package rules

import (
	"encoding/json"
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/Mobtale/mobtale-backend/internal/events/models"
)

// EncodeProperties accepts only a flat object of strings, numbers, booleans
// and nulls, within the configured sizes. Keeping it flat and small leaves
// little room for personal data to ride along with analytics.
func EncodeProperties(properties map[string]any, s models.Settings) ([]byte, error) {
	if len(properties) > s.MaxPropertyKeys {
		return nil, fmt.Errorf("properties may have at most %d keys", s.MaxPropertyKeys)
	}
	for key, value := range properties {
		switch v := value.(type) {
		case nil, bool, float64, json.Number:
		case string:
			if utf8.RuneCountInString(v) > s.MaxPropertyStringLength {
				return nil, fmt.Errorf("properties.%s is longer than %d characters", key, s.MaxPropertyStringLength)
			}
		default:
			return nil, fmt.Errorf("properties.%s must be a string, number, boolean or null", key)
		}
	}
	if properties == nil {
		properties = map[string]any{}
	}
	encoded, err := json.Marshal(properties)
	if err != nil {
		return nil, errors.New("properties must be valid JSON")
	}
	if len(encoded) > s.MaxPropertiesBytes {
		return nil, fmt.Errorf("properties are larger than %d bytes", s.MaxPropertiesBytes)
	}
	return encoded, nil
}
