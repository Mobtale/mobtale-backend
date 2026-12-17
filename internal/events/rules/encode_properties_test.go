package rules_test

import (
	"strings"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/events/rules"
)

func TestEncodeProperties(t *testing.T) {
	s := testSettings()
	got, err := rules.EncodeProperties(nil, s)
	if err != nil || string(got) != "{}" {
		t.Fatalf("nil properties: %s, %v", got, err)
	}
	got, err = rules.EncodeProperties(map[string]any{"progressPct": 50.0, "muted": true, "errorCode": "E42"}, s)
	if err != nil || string(got) != `{"errorCode":"E42","muted":true,"progressPct":50}` {
		t.Fatalf("flat properties: %s, %v", got, err)
	}
	refused := map[string]map[string]any{
		"too many keys":       {"a": 1.0, "b": 1.0, "c": 1.0, "d": 1.0},
		"nested object":       {"user": map[string]any{"phone": "x"}},
		"array":               {"answers": []any{"a"}},
		"long string":         {"note": strings.Repeat("x", 11)},
		"too many bytes, too": {"a": "0123456789", "b": "0123456789", strings.Repeat("k", 190): 1.0},
	}
	for name, properties := range refused {
		if _, err := rules.EncodeProperties(properties, s); err == nil {
			t.Errorf("%s accepted", name)
		}
	}
	if _, err := rules.EncodeProperties(map[string]any{"note": strings.Repeat("é", 10)}, s); err != nil {
		t.Errorf("ten characters, more bytes, refused: %v", err)
	}
}
