package rules

import (
	"errors"
	"slices"
	"testing"

	"github.com/Mobtale/mobtale-backend/internal/tenancy/models"
)

func TestCleanGigTypes(t *testing.T) {
	got, err := CleanGigTypes([]string{"video_poll", "video_poll"})
	if err != nil || !slices.Equal(got, []string{"video_poll"}) {
		t.Fatalf("got %v, %v", got, err)
	}
	for _, bad := range [][]string{nil, {}, {"survey"}, {"video_poll", ""}} {
		if _, err := CleanGigTypes(bad); !errors.Is(err, models.ErrInvalidGigTypes) {
			t.Errorf("%v: got %v", bad, err)
		}
	}
}
