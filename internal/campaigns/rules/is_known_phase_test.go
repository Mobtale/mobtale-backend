package rules

import "testing"

func TestIsKnownPhase(t *testing.T) {
	for _, phase := range []string{"upcoming", "running", "paused", "ended"} {
		if !IsKnownPhase(phase) {
			t.Errorf("%q not known", phase)
		}
	}
	for _, phase := range []string{"", "draft", "active", "Running"} {
		if IsKnownPhase(phase) {
			t.Errorf("%q known", phase)
		}
	}
}
